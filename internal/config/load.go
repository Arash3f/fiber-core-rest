package config

import "os"

// Load reads environment variables and fails when any required value is missing or mistyped.
func Load() (Config, error) {
	return load(os.Getenv)
}

func load(getenv func(string) string) (Config, error) {
	e := &env{get: getenv}
	var cfg Config

	loadServer(e, &cfg)
	loadSwagger(e, &cfg)
	loadCORS(e, &cfg)
	loadThrottle(e, &cfg)
	loadJWT(e, &cfg)
	loadDatabase(e, &cfg)
	loadSeed(e, &cfg)
	loadArgon(e, &cfg)

	if err := e.err(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
