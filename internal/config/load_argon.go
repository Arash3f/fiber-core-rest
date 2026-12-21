package config

func loadArgon(e *env, cfg *Config) {
	memory := e.needInt("PASSWORD_HASH_MEMORY_COST")
	timeCost := e.needInt("PASSWORD_HASH_TIME_COST")
	parallel := e.needInt("PASSWORD_HASH_PARALLELISM")

	if parallel < 1 || parallel > 255 {
		e.add("PASSWORD_HASH_PARALLELISM must be between 1 and 255")
	}
	if timeCost < 1 {
		e.add("PASSWORD_HASH_TIME_COST must be greater than 0")
	}
	if parallel >= 1 && parallel <= 255 && memory < 8*parallel {
		e.add("PASSWORD_HASH_MEMORY_COST must be at least 8 times PASSWORD_HASH_PARALLELISM")
	}
	if memory > 0 && parallel >= 1 && parallel <= 255 && memory >= 8*parallel && timeCost >= 1 {
		cfg.Argon = Argon{Memory: uint32(memory), Iterations: uint32(timeCost), Parallelism: uint8(parallel)}
	}
}
