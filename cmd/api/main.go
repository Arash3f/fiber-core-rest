// Command api is the HTTP process entry for fiber-core-rest.
//
// Boot order: env file → validated config → logger → Postgres pool →
// migrations → optional seed → Fiber app → listen, then graceful shutdown
// on SIGINT/SIGTERM.
//
// @title Fiber Core REST
// @version 1.0.0
// @description Production-oriented Fiber REST API, parallel to the NestJS core starter
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT access token.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fiber-core-rest/internal/app"
	"fiber-core-rest/internal/config"
	"fiber-core-rest/internal/db"
	"fiber-core-rest/internal/hash"
	"fiber-core-rest/internal/logx"
	"fiber-core-rest/internal/seed"
	"fiber-core-rest/internal/token"
	"fiber-core-rest/internal/user"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// Put dotenv keys into the process env (optional; Docker may already set them).
	loadEnvFile()

	cfg := mustLoadConfig()

	// Daily log files; Close flushes/closes handles when main returns.
	logger := logx.New(cfg.Env, cfg.SwaggerPath)
	defer logger.Close()

	// Bounded root context for startup work (connect, migrate, seed).
	ctx, cancelStartup := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancelStartup()

	// Postgres pool for the process lifetime; Close on exit.
	pool := mustConnectDB(ctx, cfg, logger)
	defer pool.Close()

	// Apply embedded SQL migrations once, under an advisory lock.
	if err := db.Migrate(ctx, pool); err != nil {
		logger.Error("migrate", "err", err)
		os.Exit(1)
	}

	// Wire adapters used by HTTP handlers (store, Argon2id, JWT).
	store := user.NewPostgres(pool)
	hasher := hash.New(cfg.Argon)
	tokens := token.New(cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL)

	// Optional boot accounts when SEED_ON_BOOT is true.
	if err := seed.Run(ctx, cfg, store, hasher, logger.Logger); err != nil {
		logger.Error("seed", "err", err)
		os.Exit(1)
	}

	// Build Fiber app: routes, middleware, error shape.
	application := app.New(cfg, logger, store, hasher, tokens)

	// Listen blocks; run it in a goroutine so main can wait on signals too.
	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", cfg.Addr())
		errCh <- application.Listen(cfg.Addr())
	}()

	// Ctrl+C / SIGTERM → graceful shutdown path below.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh:
		// Server exited on its own (bind failure, etc.).
		if err != nil {
			logger.Error("server stopped", "err", err)
			os.Exit(1)
		}
	case <-stop:
		// Drain in-flight requests for up to 10s, then exit.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := application.ShutdownWithContext(shutdownCtx); err != nil {
			logger.Error("shutdown", "err", err)
		}
	}
}

// mustLoadConfig validates process env into a typed Config, or exits.
func mustLoadConfig() config.Config {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

// mustConnectDB opens a bounded pgx pool, or logs and exits if Postgres is unreachable.
func mustConnectDB(ctx context.Context, cfg config.Config, logger *logx.Logger) *pgxpool.Pool {
	pool, err := db.Connect(ctx, cfg.DatabaseURL, cfg.PoolMax)
	if err != nil {
		logger.Error("database", "err", err)
		os.Exit(1)
	}
	return pool
}

// loadEnvFile loads process env from a dotenv file before config.Load.
// ENV_FILE wins when set; otherwise .env.dev is used if that file exists.
// Missing both is fine — values may already come from the real environment.
func loadEnvFile() {
	file := os.Getenv("ENV_FILE")
	if file == "" {
		if _, err := os.Stat(".env.dev"); err == nil {
			file = ".env.dev"
		}
	}
	if file == "" {
		return
	}
	if err := godotenv.Load(file); err != nil {
		log.Fatalf("load env file %s: %v", file, err)
	}
}
