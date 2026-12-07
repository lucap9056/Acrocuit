package main

import (
	"acrocuit/internal/logs"
	"acrocuit/internal/options"
	"acrocuit/internal/setup"
	"acrocuit/internal/storage/postgres"
	"acrocuit/internal/storage/sqlite"
	"context"
	"time"

	"go.uber.org/zap"
)

func main() {
	cfg := setup.Load()

	logs.InitLogger(cfg.Logging)
	defer logs.Sync()

	database := cfg.Options.Database

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	switch database.Driver {
	case options.DriverPostgres:
		initPostgres(ctx, database.Source)
	case options.DriverSQLite:
		initSQLite(ctx, database.Source)
	default:
		logs.Out.Fatal("unsupported database driver", zap.String("driver", string(database.Driver)))
	}
}

func initSQLite(ctx context.Context, path string) {
	db, err := sqlite.Connect(ctx, path)
	if err != nil {
		logs.Out.Fatal("connect to database failed", zap.Error(err))
	}
	defer db.Close()

	if err := sqlite.Migrate(ctx, db); err != nil {
		logs.Out.Fatal("migrate failed", zap.Error(err))
	}
	logs.Out.Info("schema migrated")
}

func initPostgres(ctx context.Context, dsn string) {
	pool, err := postgres.Connect(ctx, dsn)
	if err != nil {
		logs.Out.Fatal("connect to database failed", zap.Error(err))
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool); err != nil {
		logs.Out.Fatal("migrate failed", zap.Error(err))
	}
	logs.Out.Info("schema migrated")
}
