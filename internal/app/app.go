package app

import (
	"fmt"
	"strings"
	"time"

	"fiber-core-rest/internal/errx"
	"fiber-core-rest/internal/auth"
	"fiber-core-rest/internal/config"
	"fiber-core-rest/internal/hash"
	"fiber-core-rest/internal/health"
	"fiber-core-rest/internal/httpx"
	"fiber-core-rest/internal/logx"
	"fiber-core-rest/internal/token"
	"fiber-core-rest/internal/user"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

const (
	bodyLimit    = 10 * 1024 * 1024
	readTimeout  = 15 * time.Second
	writeTimeout = 15 * time.Second
	idleTimeout  = 60 * time.Second
)

// New builds the HTTP application: security headers, optional access token,
// auth throttling, and the same routes as the Nest starter.
func New(cfg config.Config, logger *logx.Logger, store user.Store, hasher hash.Hasher, tokens *token.Service) *fiber.App {
	application := fiber.New(fiber.Config{
		BodyLimit:             bodyLimit,
		ReadTimeout:           readTimeout,
		WriteTimeout:          writeTimeout,
		IdleTimeout:           idleTimeout,
		DisableStartupMessage: true,
		ServerHeader:          "",
		ProxyHeader:           fiber.HeaderXForwardedFor,
		ErrorHandler:          httpx.ErrorHandler(cfg.IsProduction(), loggerOrDiscard(logger), cfg.SwaggerPath),
	})

	application.Use(recover.New())
	application.Use(helmet.New())
	application.Use(func(c *fiber.Ctx) error {
		err := c.Next()
		c.Response().Header.Del(fiber.HeaderContentSecurityPolicy)
		c.Response().Header.Set("Cross-Origin-Resource-Policy", "cross-origin")
		c.Response().Header.Del(fiber.HeaderXPoweredBy)
		return err
	})
	application.Use(corsMiddleware(cfg, logger))
	application.Use(rejectNUL)
	application.Use(auth.OptionalAccessToken(tokens))
	if cfg.IsDevelopment() {
		application.Use(accessLog(logger))
	}

	authHandler := auth.NewHandler(auth.NewService(store, hasher, tokens))
	userHandler := user.NewHandler(user.NewService(store, hasher))
	healthHandler := health.NewHandler(store)
	throttle := authThrottle(cfg)

	health.Register(application, healthHandler)
	auth.Register(application, authHandler, store, throttle)
	user.Register(application, userHandler, auth.RequireActive(store), auth.RequireAdmin(store))

	if !cfg.IsProduction() {
		mountDocs(application, cfg)
	}

	application.Use(func(c *fiber.Ctx) error {
		return errx.NotFound(fmt.Sprintf("Cannot %s %s", c.Method(), c.Path()))
	})
	return application
}

func loggerOrDiscard(logger *logx.Logger) *logx.Logger {
	if logger == nil {
		return logx.Discard()
	}
	return logger
}

func corsMiddleware(cfg config.Config, logger *logx.Logger) fiber.Handler {
	if len(cfg.CorsOrigins) == 1 && cfg.CorsOrigins[0] == "*" {
		if cfg.IsProduction() && logger != nil {
			logger.Warn("CORS_ORIGINS is `*`: every origin is allowed")
		}
		return cors.New()
	}
	return cors.New(cors.Config{
		AllowOrigins:     strings.Join(cfg.CorsOrigins, ","),
		AllowCredentials: true,
	})
}

func authThrottle(cfg config.Config) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        cfg.ThrottleLimit,
		Expiration: cfg.ThrottleTTL,
		Next: func(*fiber.Ctx) bool {
			return cfg.IsTest()
		},
		LimitReached: func(*fiber.Ctx) error {
			return errx.TooManyRequests()
		},
	})
}

func rejectNUL(c *fiber.Ctx) error {
	if logx.ContainsNUL(c.Body()) || logx.ContainsNUL([]byte(c.OriginalURL())) {
		return NulCharacterNotAllowed
	}
	return c.Next()
}

func accessLog(logger *logx.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		logger.Info("request",
			"method", c.Method(),
			"path", c.OriginalURL(),
			"status", c.Response().StatusCode(),
			"ms", time.Since(start).Milliseconds(),
			"body", logx.Sanitize(c.Body()),
		)
		return err
	}
}
