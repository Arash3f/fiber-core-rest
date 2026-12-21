package config

func loadServer(e *env, cfg *Config) {
	cfg.Env = e.need("NODE_ENV")
	cfg.Address = e.need("SERVER_ADDRESS")
	cfg.Port = e.needInt("SERVER_PORT")

	if cfg.Env != Development && cfg.Env != Production && cfg.Env != Test {
		e.add("NODE_ENV must be one of: development, production, test")
	}
	if cfg.Port < 0 || cfg.Port > 65535 {
		e.add("SERVER_PORT must be between 0 and 65535")
	}
}
