package config

import (
	"fmt"
	"time"
)

func loadJWT(e *env, cfg *Config) {
	cfg.JWTSecret = e.need("JWT_SECRET")
	if cfg.JWTSecret != "" && len(cfg.JWTSecret) < jwtSecretMin {
		e.add(fmt.Sprintf("JWT_SECRET must be longer than or equal to %d characters", jwtSecretMin))
	}

	access := e.needInt("JWT_ACCESS_EXPIRE")
	refresh := e.needInt("JWT_REFRESH_EXPIRE")
	if access <= 0 {
		e.add("JWT_ACCESS_EXPIRE must be greater than 0")
	}
	if refresh <= 0 {
		e.add("JWT_REFRESH_EXPIRE must be greater than 0")
	}
	cfg.AccessTTL = time.Duration(access) * time.Second
	cfg.RefreshTTL = time.Duration(refresh) * time.Second
}
