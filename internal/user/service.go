package user

import (
	"context"
	"errors"
	"fmt"

	"fiber-core-rest/internal/hash"
)

// Service is the user use-case layer.
type Service struct {
	store  Store
	hasher hash.Hasher
}

func NewService(store Store, hasher hash.Hasher) *Service {
	return &Service{store: store, hasher: hasher}
}

func (s *Service) Me(ctx context.Context, userID string) (PublicUser, error) {
	user, err := s.store.FindByID(ctx, userID)
	if err != nil {
		return PublicUser{}, mapStore(err)
	}
	return user.Public(), nil
}

func (s *Service) Create(ctx context.Context, name, username, password, role string) (PublicUser, error) {
	encoded, err := s.hasher.Hash(password)
	if err != nil {
		return PublicUser{}, err
	}
	user, err := s.store.Create(ctx, CreateInput{
		Name:         name,
		Username:     username,
		PasswordHash: encoded,
		Role:         role,
	})
	if err != nil {
		return PublicUser{}, mapStore(err)
	}
	return user.Public(), nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) (Page, error) {
	count, users, err := s.store.List(ctx, filter)
	if err != nil {
		var sortErr error
		if errors.Is(err, ErrInvalidSort) {
			sortErr = InvalidSortField.WithDeveloper(fmt.Sprintf("%q is not a sortable field on Users", filter.SortField))
		}
		if sortErr != nil {
			return Page{}, sortErr
		}
		return Page{}, mapStore(err)
	}
	data := make([]PublicUser, 0, len(users))
	for _, user := range users {
		data = append(data, user.Public())
	}
	return Page{Count: count, Data: data}, nil
}

func (s *Service) Update(ctx context.Context, id string, patch ProfilePatch) (PublicUser, error) {
	user, err := s.store.UpdateProfile(ctx, id, patch)
	if err != nil {
		return PublicUser{}, mapStore(err)
	}
	return user.Public(), nil
}

func (s *Service) UpdateMe(ctx context.Context, userID string, name, username *string) (PublicUser, error) {
	return s.Update(ctx, userID, ProfilePatch{Name: name, Username: username})
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.store.Deactivate(ctx, id); err != nil {
		return mapStore(err)
	}
	return nil
}

func mapStore(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrNotFound):
		return UserNotFound
	case errors.Is(err, ErrDuplicateUsername):
		return UsernameIsDuplicated
	default:
		return err
	}
}
