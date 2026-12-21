package config

import (
	"net"
	"net/url"
	"strconv"
	"strings"
)

func loadDatabase(e *env, cfg *Config) {
	cfg.DatabaseName = e.need("DATABASE_NAME")
	cfg.DatabaseUser = e.need("DATABASE_USERNAME")
	cfg.DatabasePassword = e.need("DATABASE_PASSWORD")
	cfg.DatabasePort = e.need("DATABASE_PORT")
	cfg.DatabaseHost = e.need("DATABASE_HOST")
	cfg.DatabaseURL = strings.TrimSpace(e.get("DATABASE_CONNECTION_URL"))
	if cfg.DatabaseURL == "" {
		databaseURL := url.URL{
			Scheme:  "postgres",
			User:    url.UserPassword(cfg.DatabaseUser, cfg.DatabasePassword),
			Host:    net.JoinHostPort(cfg.DatabaseHost, cfg.DatabasePort),
			Path:    "/" + cfg.DatabaseName,
			RawPath: "/" + url.PathEscape(cfg.DatabaseName),
		}
		cfg.DatabaseURL = databaseURL.String()
	}

	cfg.PoolMax = poolDefault
	if raw := strings.TrimSpace(e.get("DATABASE_POOL_MAX")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < poolMin || n > poolMaxLimit {
			e.add("DATABASE_POOL_MAX must be an integer between 1 and 200")
		} else {
			cfg.PoolMax = int32(n)
		}
	}
}
