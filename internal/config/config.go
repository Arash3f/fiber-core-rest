package config

import (
	"fmt"
	"time"
)

const (
	Development = "development"
	Production  = "production"
	Test        = "test"

	jwtSecretMin      = 16
	poolMin           = 1
	poolMaxLimit      = 200
	poolDefault       = 10
	passwordMinLength = 8
	passwordMaxLength = 128
)

// PasswordBounds match the Nest starter (8–128).
const (
	PasswordMinLength = passwordMinLength
	PasswordMaxLength = passwordMaxLength
)

// Config is the validated process environment.
type Config struct {
	Env                string
	Address            string
	Port               int
	SwaggerDocs        string
	SwaggerPath        string
	SwaggerTitle       string
	SwaggerDescription string
	CorsOrigins        []string

	ThrottleTTL   time.Duration
	ThrottleLimit int

	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration

	DatabaseURL      string
	DatabaseName     string
	DatabaseUser     string
	DatabasePassword string
	DatabasePort     string
	DatabaseHost     string
	PoolMax          int32

	SeedOnBoot bool
	SuperUser  SeedUser
	MemberUser SeedUser

	Argon Argon
}

// SeedUser is an account created on boot when SEED_ON_BOOT is true.
type SeedUser struct {
	Name     string
	Username string
	Password string
	Role     string
}

// Argon parameters follow the node `argon2` memoryCost/timeCost/parallelism knobs.
type Argon struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
}

// Addr is host:port.
func (c Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Address, c.Port)
}

func (c Config) IsProduction() bool  { return c.Env == Production }
func (c Config) IsDevelopment() bool { return c.Env == Development }
func (c Config) IsTest() bool        { return c.Env == Test }
