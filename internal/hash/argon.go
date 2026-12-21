package hash

import (
	"fmt"

	"fiber-core-rest/internal/config"

	"github.com/alexedwards/argon2id"
)

// Hasher hashes and checks passwords and refresh tokens with Argon2id.
type Hasher interface {
	Hash(plain string) (string, error)
	Verify(encoded, plain string) (bool, error)
}

// Argon2 is the production hasher.
type Argon2 struct {
	params *argon2id.Params
}

func New(cfg config.Argon) *Argon2 {
	return &Argon2{params: &argon2id.Params{
		Memory:      cfg.Memory,
		Iterations:  cfg.Iterations,
		Parallelism: cfg.Parallelism,
		SaltLength:  16,
		KeyLength:   32,
	}}
}

func (h *Argon2) Hash(plain string) (string, error) {
	encoded, err := argon2id.CreateHash(plain, h.params)
	if err != nil {
		return "", fmt.Errorf("hash: %w", err)
	}
	return encoded, nil
}

func (h *Argon2) Verify(encoded, plain string) (bool, error) {
	ok, err := argon2id.ComparePasswordAndHash(plain, encoded)
	if err != nil {
		return false, fmt.Errorf("verify hash: %w", err)
	}
	return ok, nil
}
