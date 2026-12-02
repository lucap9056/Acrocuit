package main

import (
	"acrocuit/internal/auth"
	"acrocuit/internal/handlers"
	"acrocuit/internal/logs"
	"acrocuit/internal/options"
	"acrocuit/internal/realtime"
	"acrocuit/internal/response"
	"acrocuit/internal/setup"
	"acrocuit/internal/storage"
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lucap9056/go-lifecycle/v2/lifecycle"
	"github.com/lucap9056/go-lifecycle/v2/runner"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func main() {
	cfg := setup.Load()

	logs.InitLogger(cfg.Logging)
	defer logs.Sync()

	for _, warning := range cfg.Warnings {
		logs.Out.Warn(warning)
	}

	if !cfg.Options.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	err := runner.Run(func(lc *lifecycle.Coordinator) error {
		requireIdentity, err := auth.RequireIdentity(cfg.Options)
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
		defer cancel()
		s, err := storage.New(ctx, cfg.Options)
		if err != nil {
			return err
		}
		lc.OnExit(s.Close)

		redisClient, err := connectRedis(ctx, cfg.RedisURL)
		if err != nil {
			return err
		}
		if redisClient != nil {
			lc.OnExit(func() { redisClient.Close() })
		}

		hub := realtime.NewHub(redisClient)
		lc.OnExit(func() {
			if err := hub.Close(); err != nil {
				logs.Out.Error("realtime hub close failed", zap.Error(err))
			}
		})

		r := gin.New()
		r.Use(logs.RequestLogger(), response.Recovery())
		handlers.New(r, s, hub, requireIdentity, cfg.Options)

		listener, err := createListener(cfg.HTTP.Addr)
		if err != nil {
			return err
		}

		server := &http.Server{Handler: r}
		go func() {
			if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				lc.Exitf("server error: %v", err)
			}
		}()
		startupFields := []zap.Field{
			zap.String("addr", cfg.HTTP.Addr),
			zap.String("environment", string(cfg.Options.Environment)),
			zap.String("auth", string(cfg.Options.Auth.Mode)),
			zap.String("database", string(cfg.Options.Database.Driver)),
			zap.Bool("redis", redisClient != nil),
		}
		if cfg.Options.Database.Driver == options.DriverSQLite {
			startupFields = append(startupFields, zap.String("database_path", cfg.Options.Database.Source))
		}
		logs.Out.Info("server started", startupFields...)

		lc.OnExit(func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := server.Shutdown(shutdownCtx); err != nil {
				logs.Out.Error("server shutdown failed", zap.Error(err))
			}
		})

		return nil
	})

	if err != nil {
		logs.Out.Fatal("acrocuit exited with error", zap.Error(err))
	}
}

func connectRedis(ctx context.Context, url string) (*redis.Client, error) {
	if url == "" {
		return nil, nil
	}

	redisOpts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(redisOpts)
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, err
	}

	return client, nil
}

func createListener(addr string) (net.Listener, error) {
	path, ok := strings.CutPrefix(addr, "unix://")
	if !ok {
		return net.Listen("tcp", addr)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0777); err != nil {
		return nil, err
	}
	temp := path + ".temp"
	os.Remove(temp)
	os.Remove(path)
	l, err := net.Listen("unix", temp)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(temp, 0666); err != nil {
		l.Close()
		os.Remove(temp)
		return nil, err
	}
	if err := os.Rename(temp, path); err != nil {
		l.Close()
		os.Remove(temp)
		return nil, err
	}
	return l, nil
}
