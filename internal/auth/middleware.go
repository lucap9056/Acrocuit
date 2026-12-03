package auth

import (
	"acrocuit/internal/models"
	"acrocuit/internal/options"
	"acrocuit/internal/response"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	IdentityHeader          = "X-Forwarded-Identity"
	UserEmailHeader         = "X-Forwarded-User-Email"
	MinIdentitySecretLength = 32

	identityTokenType   = "identity+jwt"
	contextUserEmailKey = "userEmail"
	contextExpiresAtKey = "expiresAt"
)

var errInvalidIdentity = errors.New("auth: invalid identity token")

func RequireIdentity(opts *options.Options) (gin.HandlerFunc, error) {
	switch opts.Auth.Mode {
	case options.AuthModeSingleUser:
		return requireSingleUser(), nil
	case options.AuthModeForwardedHeader:
		return requireForwardedHeader(), nil
	case options.AuthModeIdentityToken:
		return requireIdentityToken(opts.Auth.IdentitySecret)
	default:
		return nil, fmt.Errorf("auth: unsupported auth mode %q", opts.Auth.Mode)
	}
}

func requireSingleUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(contextUserEmailKey, models.SingleUserEmail)
		c.Next()
	}
}

func requireForwardedHeader() gin.HandlerFunc {
	return func(c *gin.Context) {
		email := strings.TrimSpace(c.GetHeader(UserEmailHeader))
		if email == "" {
			allowAnonymous(c)
			return
		}

		c.Set(contextUserEmailKey, email)
		c.Next()
	}
}

func requireIdentityToken(identitySecret string) (gin.HandlerFunc, error) {
	secret := []byte(identitySecret)
	if len(secret) < MinIdentitySecretLength {
		return nil, fmt.Errorf("auth: IDENTITY_JWT_SECRET must be at least %d bytes", MinIdentitySecretLength)
	}

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)

	return func(c *gin.Context) {
		token := c.GetHeader(IdentityHeader)
		if token == "" {
			allowAnonymous(c)
			return
		}

		claims, err := parseIdentity(parser, secret, token)
		if err != nil {
			response.AbortError(c, http.StatusUnauthorized, "Missing or invalid identity.")
			return
		}

		c.Set(contextUserEmailKey, claims.Subject)
		c.Set(contextExpiresAtKey, claims.ExpiresAt.Time)
		c.Next()
	}, nil
}

func allowAnonymous(c *gin.Context) {
	c.Set(contextUserEmailKey, models.PublicAccessEmail)
	c.Next()
}

func parseIdentity(parser *jwt.Parser, secret []byte, token string) (*jwt.RegisteredClaims, error) {
	var claims jwt.RegisteredClaims
	_, err := parser.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		if t.Header["typ"] != identityTokenType {
			return nil, errInvalidIdentity
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}

	if claims.Subject == "" {
		return nil, errInvalidIdentity
	}

	return &claims, nil
}

func UserEmail(c *gin.Context) string {
	email, _ := c.Get(contextUserEmailKey)
	s, _ := email.(string)
	return s
}

func ExpiresAt(c *gin.Context) (time.Time, bool) {
	value, _ := c.Get(contextExpiresAtKey)
	expiresAt, ok := value.(time.Time)
	return expiresAt, ok
}
