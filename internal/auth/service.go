package auth

import (
	"context"
	"errors"

	"fiber-core-rest/internal/hash"
	"fiber-core-rest/internal/token"
	"fiber-core-rest/internal/user"
)

// Tokens is the login, register, and refresh response.
type Tokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

// Success is the Nest success envelope.
type Success struct {
	Success bool `json:"success"`
}

// Service covers login, registration, rotation, and password changes.
type Service struct {
	users  user.Store
	hasher hash.Hasher
	tokens *token.Service
}

func NewService(users user.Store, hasher hash.Hasher, tokens *token.Service) *Service {
	return &Service{users: users, hasher: hasher, tokens: tokens}
}

func (s *Service) LogIn(ctx context.Context, username, password string) (Tokens, error) {
	account, err := s.users.FindByUsername(ctx, user.NormalizeUsername(username))
	if errors.Is(err, user.ErrNotFound) {
		return Tokens{}, IncorrectUsernameOrPassword
	}
	if err != nil {
		return Tokens{}, err
	}
	if !account.Active {
		return Tokens{}, InactiveUser
	}
	ok, err := s.hasher.Verify(account.PasswordHash, password)
	if err != nil {
		return Tokens{}, err
	}
	if !ok {
		return Tokens{}, IncorrectUsernameOrPassword
	}
	return s.issue(ctx, account)
}

func (s *Service) Register(ctx context.Context, name, username, password string) (Tokens, error) {
	encoded, err := s.hasher.Hash(password)
	if err != nil {
		return Tokens{}, err
	}
	if _, err := s.users.Create(ctx, user.CreateInput{
		Name:         name,
		Username:     username,
		PasswordHash: encoded,
		Role:         user.RoleMember,
	}); err != nil {
		if errors.Is(err, user.ErrDuplicateUsername) {
			return Tokens{}, user.UsernameIsDuplicated
		}
		return Tokens{}, err
	}
	return s.LogIn(ctx, username, password)
}

func (s *Service) Logout(ctx context.Context, userID string) (Success, error) {
	if err := s.users.ClearRefreshToken(ctx, userID); err != nil {
		return Success{}, mapMissing(err)
	}
	return Success{Success: true}, nil
}

func (s *Service) ChangePassword(ctx context.Context, userID, newPassword string) (Success, error) {
	encoded, err := s.hasher.Hash(newPassword)
	if err != nil {
		return Success{}, err
	}
	if err := s.users.ReplacePassword(ctx, userID, encoded); err != nil {
		return Success{}, mapMissing(err)
	}
	return Success{Success: true}, nil
}

func (s *Service) ChangeMyPassword(ctx context.Context, userID, current, next string) (Success, error) {
	account, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, user.ErrNotFound) {
		return Success{}, user.UserNotFound
	}
	if err != nil {
		return Success{}, err
	}
	ok, err := s.hasher.Verify(account.PasswordHash, current)
	if err != nil {
		return Success{}, err
	}
	if !ok {
		return Success{}, IncorrectCurrentPassword
	}
	return s.ChangePassword(ctx, userID, next)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (Tokens, error) {
	claims, err := s.tokens.Parse(refreshToken, token.TypeRefresh)
	if err != nil {
		return Tokens{}, InValidRefreshToken
	}
	account, err := s.users.FindByID(ctx, claims.ID)
	if err != nil && !errors.Is(err, user.ErrNotFound) {
		return Tokens{}, err
	}
	if account == nil || !account.Active || account.RefreshTokenHash == nil {
		return Tokens{}, UserIsNotAuthorized
	}
	ok, err := s.hasher.Verify(*account.RefreshTokenHash, refreshToken)
	if err != nil {
		return Tokens{}, err
	}
	if !ok {
		return Tokens{}, InValidRefreshToken
	}
	return s.rotate(ctx, account, *account.RefreshTokenHash)
}

func (s *Service) rotate(ctx context.Context, account *user.User, oldHash string) (Tokens, error) {
	username := user.NormalizeUsername(account.Username)
	access, err := s.tokens.SignAccess(account.ID, username)
	if err != nil {
		return Tokens{}, err
	}
	refresh, err := s.tokens.SignRefresh(account.ID, username)
	if err != nil {
		return Tokens{}, err
	}
	encoded, err := s.hasher.Hash(refresh)
	if err != nil {
		return Tokens{}, err
	}
	if err := s.users.RotateRefreshToken(ctx, account.ID, oldHash, encoded); err != nil {
		if errors.Is(err, user.ErrRefreshConflict) {
			return Tokens{}, InValidRefreshToken
		}
		return Tokens{}, mapMissing(err)
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) issue(ctx context.Context, account *user.User) (Tokens, error) {
	username := user.NormalizeUsername(account.Username)
	access, err := s.tokens.SignAccess(account.ID, username)
	if err != nil {
		return Tokens{}, err
	}
	refresh, err := s.tokens.SignRefresh(account.ID, username)
	if err != nil {
		return Tokens{}, err
	}
	encoded, err := s.hasher.Hash(refresh)
	if err != nil {
		return Tokens{}, err
	}
	if err := s.users.SaveRefreshToken(ctx, account.ID, encoded); err != nil {
		return Tokens{}, mapMissing(err)
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

func mapMissing(err error) error {
	if errors.Is(err, user.ErrNotFound) {
		return user.UserNotFound
	}
	return err
}
