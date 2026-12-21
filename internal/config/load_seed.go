package config

func loadSeed(e *env, cfg *Config) {
	cfg.SeedOnBoot = e.needBool("SEED_ON_BOOT")
	cfg.SuperUser = SeedUser{
		Name:     e.need("SUPER_USER_NAME"),
		Username: e.need("SUPER_USER_USERNAME"),
		Password: e.need("SUPER_USER_PASSWORD"),
		Role:     "Admin",
	}
	cfg.MemberUser = SeedUser{
		Name:     e.need("MEMBER_USER_NAME"),
		Username: e.need("MEMBER_USER_USERNAME"),
		Password: e.need("MEMBER_USER_PASSWORD"),
		Role:     "Member",
	}
}
