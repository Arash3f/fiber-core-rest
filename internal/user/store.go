package user

import (
	"context"
	"errors"
)

var (
	ErrNotFound          = errors.New("user not found")
	ErrDuplicateUsername = errors.New("duplicate username")
	ErrInvalidSort       = errors.New("invalid sort field")
	ErrRefreshConflict   = errors.New("refresh token already rotated")
)

// Store is the user persistence port. Postgres is the production adapter.
type Store interface {
	Ping(ctx context.Context) error
	FindByID(ctx context.Context, id string) (*User, error)
	FindByUsername(ctx context.Context, username string) (*User, error)
	Create(ctx context.Context, in CreateInput) (*User, error)
	UpdateProfile(ctx context.Context, id string, patch ProfilePatch) (*User, error)
	List(ctx context.Context, filter ListFilter) (int, []User, error)
	ReplacePassword(ctx context.Context, id, passwordHash string) error
	SaveRefreshToken(ctx context.Context, id, refreshHash string) error
	RotateRefreshToken(ctx context.Context, id, oldHash, newHash string) error
	ClearRefreshToken(ctx context.Context, id string) error
	Deactivate(ctx context.Context, id string) error
	UpsertSeed(ctx context.Context, in CreateInput) error
}
