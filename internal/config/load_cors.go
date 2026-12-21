package config

import "strings"

func loadCORS(e *env, cfg *Config) {
	cors := e.need("CORS_ORIGINS")
	for _, origin := range strings.Split(cors, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			cfg.CorsOrigins = append(cfg.CorsOrigins, origin)
		}
	}
	if len(cfg.CorsOrigins) == 0 && cors != "" {
		e.add("CORS_ORIGINS should not be empty")
	}
}
