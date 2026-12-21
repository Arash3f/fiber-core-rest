package config

import "time"

func loadThrottle(e *env, cfg *Config) {
	ttl := e.needInt("THROTTLE_TTL_MS")
	limit := e.needInt("THROTTLE_LIMIT")
	if ttl <= 0 {
		e.add("THROTTLE_TTL_MS must be greater than 0")
	}
	if limit <= 0 {
		e.add("THROTTLE_LIMIT must be greater than 0")
	}
	cfg.ThrottleTTL = time.Duration(ttl) * time.Millisecond
	cfg.ThrottleLimit = limit
}
