package config_test

import (
	"net/url"
	"strings"
	"testing"

	"fiber-core-rest/internal/config"
	"fiber-core-rest/tests/testutil"
)

func TestLoadBuildsDatabaseURLFromCredentials(t *testing.T) {
	testutil.SetValidEnv(t)
	t.Setenv("DATABASE_CONNECTION_URL", "")
	t.Setenv("DATABASE_HOST", "::1")
	t.Setenv("DATABASE_NAME", "test/db")
	const password = "p@ss:/#%?"
	t.Setenv("DATABASE_PASSWORD", password)

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	dsn, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		t.Fatal("invalid generated database URL")
	}
	decodedPassword, present := dsn.User.Password()
	if !present || decodedPassword != password || dsn.Host != "[::1]:5435" || dsn.EscapedPath() != "/test%2Fdb" {
		t.Fatal("generated database URL did not preserve the connection settings")
	}
}

func TestLoadRequiresSecretLength(t *testing.T) {
	testutil.SetValidEnv(t)
	t.Setenv("JWT_SECRET", "short")
	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET error, got %v", err)
	}
}

func TestLoadDefaultsPool(t *testing.T) {
	testutil.SetValidEnv(t)
	t.Setenv("DATABASE_POOL_MAX", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PoolMax != 10 {
		t.Fatalf("pool = %d", cfg.PoolMax)
	}
	if cfg.AccessTTL.Seconds() != 900 {
		t.Fatalf("access ttl = %s", cfg.AccessTTL)
	}
	if !cfg.SeedOnBoot || cfg.SuperUser.Role != "Admin" || cfg.MemberUser.Role != "Member" {
		t.Fatalf("seed config = %+v %+v", cfg.SuperUser, cfg.MemberUser)
	}
}

func TestLoadRejectsBadEnv(t *testing.T) {
	testutil.SetValidEnv(t)
	t.Setenv("NODE_ENV", "staging")
	t.Setenv("SEED_ON_BOOT", "yes")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error")
	}
}
