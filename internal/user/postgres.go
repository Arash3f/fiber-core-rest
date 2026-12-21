package user

import (
	"context"
	"errors"
	"time"

	"fiber-core-rest/internal/db/dbgen"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres is the pgx + sqlc adapter for Store.
type Postgres struct {
	pool *pgxpool.Pool
	q    *dbgen.Queries
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool, q: dbgen.New(pool)}
}

func (p *Postgres) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}

func (p *Postgres) FindByID(ctx context.Context, id string) (*User, error) {
	row, err := p.q.FindUserByID(ctx, id)
	return mapFindByID(row, err)
}

func (p *Postgres) FindByUsername(ctx context.Context, username string) (*User, error) {
	row, err := p.q.FindUserByUsername(ctx, username)
	return mapFindByUsername(row, err)
}

func (p *Postgres) Create(ctx context.Context, in CreateInput) (*User, error) {
	row, err := p.q.CreateUser(ctx, dbgen.CreateUserParams{
		ID:           NewID(),
		Username:     NormalizeUsername(in.Username),
		Name:         in.Name,
		Role:         in.Role,
		PasswordHash: in.PasswordHash,
	})
	if err != nil {
		if isUnique(err) {
			return nil, ErrDuplicateUsername
		}
		return nil, err
	}
	return mapCreate(row), nil
}

func (p *Postgres) UpdateProfile(ctx context.Context, id string, patch ProfilePatch) (*User, error) {
	row, err := p.q.UpdateUserProfile(ctx, dbgen.UpdateUserProfileParams{
		ID:       id,
		Name:     textPtr(patch.Name),
		Username: textPtr(normalizeUsernamePtr(patch.Username)),
		Active:   boolPtr(patch.Active),
		Role:     nullRole(patch.Role),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if isUnique(err) {
			return nil, ErrDuplicateUsername
		}
		return nil, err
	}
	return mapUpdate(row), nil
}

func (p *Postgres) List(ctx context.Context, filter ListFilter) (int, []User, error) {
	if _, err := OrderClause(filter.SortField, filter.SortDescending); err != nil {
		return 0, nil, err
	}

	params, err := listParams(filter)
	if err != nil {
		return 0, nil, err
	}

	count, err := p.q.CountUsers(ctx, dbgen.CountUsersParams{
		ID:       params.ID,
		Username: params.Username,
		Name:     params.Name,
		Role:     params.Role,
		Active:   params.Active,
	})
	if err != nil {
		return 0, nil, err
	}

	rows, err := p.q.ListUsers(ctx, params)
	if err != nil {
		return 0, nil, err
	}

	users := make([]User, 0, len(rows))
	for _, row := range rows {
		users = append(users, *mapList(row))
	}
	return int(count), users, nil
}

func (p *Postgres) ReplacePassword(ctx context.Context, id, passwordHash string) error {
	return p.execRows(p.q.ReplacePassword(ctx, dbgen.ReplacePasswordParams{
		ID:           id,
		PasswordHash: passwordHash,
	}))
}

func (p *Postgres) SaveRefreshToken(ctx context.Context, id, refreshHash string) error {
	return p.execRows(p.q.SaveRefreshToken(ctx, dbgen.SaveRefreshTokenParams{
		ID:               id,
		RefreshTokenHash: pgtype.Text{String: refreshHash, Valid: true},
	}))
}

func (p *Postgres) RotateRefreshToken(ctx context.Context, id, oldHash, newHash string) error {
	n, err := p.q.RotateRefreshToken(ctx, dbgen.RotateRefreshTokenParams{
		ID:                  id,
		OldRefreshTokenHash: pgtype.Text{String: oldHash, Valid: true},
		NewRefreshTokenHash: pgtype.Text{String: newHash, Valid: true},
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrRefreshConflict
	}
	return nil
}

func (p *Postgres) ClearRefreshToken(ctx context.Context, id string) error {
	return p.execRows(p.q.ClearRefreshToken(ctx, id))
}

func (p *Postgres) Deactivate(ctx context.Context, id string) error {
	return p.execRows(p.q.DeactivateUser(ctx, id))
}

func (p *Postgres) UpsertSeed(ctx context.Context, in CreateInput) error {
	return p.q.UpsertSeedUser(ctx, dbgen.UpsertSeedUserParams{
		ID:           NewID(),
		Username:     NormalizeUsername(in.Username),
		Name:         in.Name,
		Role:         in.Role,
		PasswordHash: in.PasswordHash,
	})
}

func (p *Postgres) execRows(n int64, err error) error {
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func listParams(filter ListFilter) (dbgen.ListUsersParams, error) {
	id, err := optionalUUID(filter.ID)
	if err != nil {
		return dbgen.ListUsersParams{}, err
	}
	return dbgen.ListUsersParams{
		ID:        id,
		Username:  textPtr(likePtr(filter.Username)),
		Name:      textPtr(likePtr(filter.Name)),
		Role:      textPtr(filter.Role),
		Active:    boolPtr(filter.Active),
		SortField: filter.SortField,
		SortDesc:  filter.SortDescending,
		TakeCount: int32(filter.Take),
		SkipCount: int32(filter.Skip),
	}, nil
}

func likePtr(value *string) *string {
	if value == nil {
		return nil
	}
	pattern := LikeContains(*value)
	return &pattern
}

func normalizeUsernamePtr(value *string) *string {
	if value == nil {
		return nil
	}
	normalized := NormalizeUsername(*value)
	return &normalized
}

func textPtr(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func boolPtr(value *bool) pgtype.Bool {
	if value == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *value, Valid: true}
}

func nullRole(value *string) dbgen.NullRole {
	if value == nil {
		return dbgen.NullRole{}
	}
	return dbgen.NullRole{Role: dbgen.Role(*value), Valid: true}
}

func optionalUUID(value *string) (pgtype.UUID, error) {
	if value == nil {
		return pgtype.UUID{}, nil
	}
	id, err := uuid.Parse(*value)
	if err != nil {
		return pgtype.UUID{}, err
	}
	return pgtype.UUID{Bytes: id, Valid: true}, nil
}

func refreshPtr(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	s := value.String
	return &s
}

func mapUser(id, username, name string, active bool, role, passwordHash string, refresh pgtype.Text, created, updated time.Time) *User {
	return &User{
		ID:               id,
		Username:         username,
		Name:             name,
		Active:           active,
		Role:             role,
		PasswordHash:     passwordHash,
		RefreshTokenHash: refreshPtr(refresh),
		CreatedDate:      created,
		UpdatedDate:      updated,
	}
}

func mapFindByID(row dbgen.FindUserByIDRow, err error) (*User, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return mapUser(row.ID, row.Username, row.Name, row.Active, row.Role, row.PasswordHash, row.RefreshTokenHash, row.CreatedDate, row.UpdatedDate), nil
}

func mapFindByUsername(row dbgen.FindUserByUsernameRow, err error) (*User, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return mapUser(row.ID, row.Username, row.Name, row.Active, row.Role, row.PasswordHash, row.RefreshTokenHash, row.CreatedDate, row.UpdatedDate), nil
}

func mapCreate(row dbgen.CreateUserRow) *User {
	return mapUser(row.ID, row.Username, row.Name, row.Active, row.Role, row.PasswordHash, row.RefreshTokenHash, row.CreatedDate, row.UpdatedDate)
}

func mapUpdate(row dbgen.UpdateUserProfileRow) *User {
	return mapUser(row.ID, row.Username, row.Name, row.Active, row.Role, row.PasswordHash, row.RefreshTokenHash, row.CreatedDate, row.UpdatedDate)
}

func mapList(row dbgen.ListUsersRow) *User {
	return mapUser(row.ID, row.Username, row.Name, row.Active, row.Role, row.PasswordHash, row.RefreshTokenHash, row.CreatedDate, row.UpdatedDate)
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
