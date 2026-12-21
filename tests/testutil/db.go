package testutil

import (
	"context"
	"os"
	"testing"
	"time"

	"fiber-core-rest/internal/db"
	"fiber-core-rest/internal/user"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultPoolMax int32 = 5

// OpenTestPool runs migrations in a new schema for each test.
// Skips the test when the URL is unset.
func OpenTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("invalid TEST_DATABASE_URL")
	}
	admin, err := pgx.ConnectConfig(ctx, cfg.ConnConfig.Copy())
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(func() {
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Second)
		defer cancel()
		if err := admin.Close(closeCtx); err != nil {
			t.Errorf("close test database connection: %v", err)
		}
	})

	schema := "fiber_test_" + uuid.NewString()
	quotedSchema := pgx.Identifier{schema}.Sanitize()
	// The schema name comes from a UUID and is quoted as a PostgreSQL identifier.
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quotedSchema); err != nil { //nolint:gosec // DDL identifiers cannot be parameters.
		t.Fatalf("create test schema: %v", err)
	}
	t.Cleanup(func() {
		dropCtx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(dropCtx, "DROP SCHEMA "+quotedSchema+" CASCADE"); err != nil { //nolint:gosec // Drop the generated schema only.
			t.Errorf("drop test schema: %v", err)
		}
	})

	cfg.MaxConns = defaultPoolMax
	cfg.MinConns = 0
	cfg.ConnConfig.RuntimeParams["search_path"] = quotedSchema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("open test pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return pool
}

// NewPostgresStore opens a migrated test pool and returns a Postgres store.
func NewPostgresStore(t *testing.T) (*user.Postgres, *pgxpool.Pool) {
	t.Helper()
	pool := OpenTestPool(t)
	return user.NewPostgres(pool), pool
}
