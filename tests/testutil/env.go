package testutil

import "testing"

// SetValidEnv installs a complete, valid process environment for config.Load tests.
func SetValidEnv(t *testing.T) {
	t.Helper()
	for key, value := range map[string]string{
		"NODE_ENV":                  "development",
		"SERVER_ADDRESS":            "0.0.0.0",
		"SERVER_PORT":               "3000",
		"SWAGGER_DOCS_PATH":         "docs",
		"SWAGGER_PATH":              "api_docs",
		"SWAGGER_TITLE":             "Fiber",
		"SWAGGER_DESCRIPTION":       "API",
		"CORS_ORIGINS":              "*",
		"THROTTLE_TTL_MS":           "60000",
		"THROTTLE_LIMIT":            "10",
		"JWT_SECRET":                JWTSecret,
		"JWT_ACCESS_EXPIRE":         "900",
		"JWT_REFRESH_EXPIRE":        "604800",
		"DATABASE_CONNECTION_URL":   "postgres://fiber:fiber@localhost:5435/fiber",
		"DATABASE_NAME":             "fiber",
		"DATABASE_USERNAME":         "fiber",
		"DATABASE_PASSWORD":         "fiber",
		"DATABASE_PORT":             "5435",
		"DATABASE_HOST":             "localhost",
		"DATABASE_POOL_MAX":         "10",
		"SEED_ON_BOOT":              "true",
		"SUPER_USER_NAME":           "admin",
		"SUPER_USER_USERNAME":       "admin",
		"SUPER_USER_PASSWORD":       "admin",
		"MEMBER_USER_NAME":          "member",
		"MEMBER_USER_USERNAME":      "member",
		"MEMBER_USER_PASSWORD":      "member",
		"PASSWORD_HASH_MEMORY_COST": "65536",
		"PASSWORD_HASH_TIME_COST":   "2",
		"PASSWORD_HASH_PARALLELISM": "1",
	} {
		t.Setenv(key, value)
	}
}
