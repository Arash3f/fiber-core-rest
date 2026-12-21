package testutil

import (
	"time"

	"fiber-core-rest/internal/app"
	"fiber-core-rest/internal/config"
	"fiber-core-rest/internal/logx"
	"fiber-core-rest/internal/token"
	"fiber-core-rest/internal/user"

	"github.com/gofiber/fiber/v2"
)

const JWTSecret = "0123456789abcdef"

// Config returns a minimal config suitable for Fiber app tests.
func Config() config.Config {
	return config.Config{
		Env:                config.Test,
		SwaggerDocs:        "docs",
		SwaggerPath:        "api_docs",
		SwaggerTitle:       "Fiber Core REST",
		SwaggerDescription: "test",
		CorsOrigins:        []string{"*"},
		ThrottleLimit:      20,
		ThrottleTTL:        time.Minute,
	}
}

// NewApp builds the HTTP app with in-memory deps for contract tests.
func NewApp(store user.Store) *fiber.App {
	return app.New(
		Config(),
		logx.Discard(),
		store,
		FakeHash{},
		token.New(JWTSecret, time.Minute, 2*time.Minute),
	)
}

// NewTokens returns a JWT service with the shared test secret.
func NewTokens(access, refresh time.Duration) *token.Service {
	return token.New(JWTSecret, access, refresh)
}
