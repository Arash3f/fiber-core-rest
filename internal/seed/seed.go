package seed

import (
	"context"
	"fmt"
	"log/slog"

	"fiber-core-rest/internal/config"
	"fiber-core-rest/internal/hash"
	"fiber-core-rest/internal/user"
)

// Run upserts the configured admin and member when SEED_ON_BOOT is true.
// An existing username keeps its password; name, role, and active are refreshed.
func Run(ctx context.Context, cfg config.Config, store user.Store, hasher hash.Hasher, logger *slog.Logger) error {
	if !cfg.SeedOnBoot {
		return nil
	}
	for _, account := range []config.SeedUser{cfg.SuperUser, cfg.MemberUser} {
		logger.Info("seeding user", "username", account.Username, "role", account.Role)
		encoded, err := hasher.Hash(account.Password)
		if err != nil {
			return fmt.Errorf("seed %s: %w", account.Username, err)
		}
		if err := store.UpsertSeed(ctx, user.CreateInput{
			Name:         account.Name,
			Username:     account.Username,
			PasswordHash: encoded,
			Role:         account.Role,
		}); err != nil {
			return fmt.Errorf("seed %s: %w", account.Username, err)
		}
	}
	logger.Info("seed finished")
	return nil
}
