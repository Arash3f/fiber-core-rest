package user

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// Memory is an in-memory store used by unit and HTTP tests.
type Memory struct {
	mu    sync.Mutex
	users map[string]*User
}

func NewMemory() *Memory {
	return &Memory{users: map[string]*User{}}
}

func (m *Memory) Ping(context.Context) error { return nil }

func (m *Memory) FindByID(_ context.Context, id string) (*User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, ok := m.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	clone := *user
	return &clone, nil
}

func (m *Memory) FindByUsername(_ context.Context, username string) (*User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, user := range m.users {
		if user.Username == username {
			clone := *user
			return &clone, nil
		}
	}
	return nil, ErrNotFound
}

func (m *Memory) Create(_ context.Context, in CreateInput) (*User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	username := NormalizeUsername(in.Username)
	for _, user := range m.users {
		if user.Username == username {
			return nil, ErrDuplicateUsername
		}
	}
	now := time.Now().UTC()
	user := &User{
		ID:           NewID(),
		Username:     username,
		Name:         in.Name,
		Active:       true,
		Role:         in.Role,
		PasswordHash: in.PasswordHash,
		CreatedDate:  now,
		UpdatedDate:  now,
	}
	m.users[user.ID] = user
	clone := *user
	return &clone, nil
}

func (m *Memory) UpdateProfile(_ context.Context, id string, patch ProfilePatch) (*User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, ok := m.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	if patch.Username != nil {
		username := NormalizeUsername(*patch.Username)
		for _, other := range m.users {
			if other.ID != id && other.Username == username {
				return nil, ErrDuplicateUsername
			}
		}
		user.Username = username
	}
	if patch.Name != nil {
		user.Name = *patch.Name
	}
	if patch.Active != nil {
		user.Active = *patch.Active
	}
	if patch.Role != nil {
		user.Role = *patch.Role
	}
	user.UpdatedDate = time.Now().UTC()
	clone := *user
	return &clone, nil
}

func (m *Memory) List(_ context.Context, filter ListFilter) (int, []User, error) {
	if _, err := OrderClause(filter.SortField, filter.SortDescending); err != nil {
		return 0, nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	matched := make([]User, 0)
	for _, user := range m.users {
		if filter.ID != nil && user.ID != *filter.ID {
			continue
		}
		if filter.Username != nil && !strings.Contains(strings.ToLower(user.Username), strings.ToLower(*filter.Username)) {
			continue
		}
		if filter.Name != nil && !strings.Contains(strings.ToLower(user.Name), strings.ToLower(*filter.Name)) {
			continue
		}
		if filter.Role != nil && user.Role != *filter.Role {
			continue
		}
		if filter.Active != nil && user.Active != *filter.Active {
			continue
		}
		matched = append(matched, *user)
	}
	sort.SliceStable(matched, func(i, j int) bool {
		return lessUsers(matched[i], matched[j], filter.SortField, filter.SortDescending)
	})
	count := len(matched)
	if filter.Skip > len(matched) {
		return count, []User{}, nil
	}
	matched = matched[filter.Skip:]
	if filter.Take < len(matched) {
		matched = matched[:filter.Take]
	}
	return count, matched, nil
}

func lessUsers(a, b User, field string, descending bool) bool {
	less := false
	switch field {
	case "":
		if !a.CreatedDate.Equal(b.CreatedDate) {
			less = a.CreatedDate.Before(b.CreatedDate)
		} else {
			less = a.ID < b.ID
		}
		return less
	case "username":
		less = a.Username < b.Username
	case "name":
		less = a.Name < b.Name
	case "role":
		less = a.Role < b.Role
	case "id":
		less = a.ID < b.ID
	case "createdDate":
		less = a.CreatedDate.Before(b.CreatedDate)
	case "updatedDate":
		less = a.UpdatedDate.Before(b.UpdatedDate)
	case "active":
		less = !a.Active && b.Active
	default:
		less = a.ID < b.ID
	}
	if descending {
		return !less && !sameSortKey(a, b, field)
	}
	return less
}

func sameSortKey(a, b User, field string) bool {
	switch field {
	case "username":
		return a.Username == b.Username
	case "name":
		return a.Name == b.Name
	case "role":
		return a.Role == b.Role
	case "active":
		return a.Active == b.Active
	default:
		return false
	}
}

func (m *Memory) ReplacePassword(_ context.Context, id, passwordHash string) error {
	return m.mutate(id, func(user *User) {
		user.PasswordHash = passwordHash
		user.RefreshTokenHash = nil
	})
}

func (m *Memory) SaveRefreshToken(_ context.Context, id, refreshHash string) error {
	return m.mutate(id, func(user *User) {
		user.RefreshTokenHash = &refreshHash
	})
}

func (m *Memory) RotateRefreshToken(_ context.Context, id, oldHash, newHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	account, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	if account.RefreshTokenHash == nil || *account.RefreshTokenHash != oldHash {
		return ErrRefreshConflict
	}
	account.RefreshTokenHash = &newHash
	account.UpdatedDate = time.Now().UTC()
	return nil
}

func (m *Memory) ClearRefreshToken(_ context.Context, id string) error {
	return m.mutate(id, func(user *User) {
		user.RefreshTokenHash = nil
	})
}

func (m *Memory) Deactivate(_ context.Context, id string) error {
	return m.mutate(id, func(user *User) {
		user.Active = false
		user.RefreshTokenHash = nil
	})
}

func (m *Memory) UpsertSeed(_ context.Context, in CreateInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	username := NormalizeUsername(in.Username)
	for _, user := range m.users {
		if user.Username == username {
			user.Name = in.Name
			user.Role = in.Role
			user.Active = true
			user.UpdatedDate = time.Now().UTC()
			return nil
		}
	}
	now := time.Now().UTC()
	user := &User{
		ID:           NewID(),
		Username:     username,
		Name:         in.Name,
		Active:       true,
		Role:         in.Role,
		PasswordHash: in.PasswordHash,
		CreatedDate:  now,
		UpdatedDate:  now,
	}
	m.users[user.ID] = user
	return nil
}

func (m *Memory) mutate(id string, fn func(*User)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	fn(user)
	user.UpdatedDate = time.Now().UTC()
	return nil
}
