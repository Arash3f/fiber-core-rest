package user

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	RoleAdmin  = "Admin"
	RoleMember = "Member"
)

// User is a stored account, including secrets. Handlers must return Public().
type User struct {
	ID               string
	Username         string
	Name             string
	Active           bool
	Role             string
	PasswordHash     string
	RefreshTokenHash *string
	CreatedDate      time.Time
	UpdatedDate      time.Time
}

// PublicUser is the response shape shared with the Nest UserModel.
type PublicUser struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Username    string `json:"username"`
	Active      bool   `json:"active"`
	Role        string `json:"role"`
	CreatedDate string `json:"createdDate"`
	UpdatedDate string `json:"updatedDate"`
}

// Public drops password and refresh-token hashes.
func (u User) Public() PublicUser {
	return PublicUser{
		ID:          u.ID,
		Name:        u.Name,
		Username:    u.Username,
		Active:      u.Active,
		Role:        u.Role,
		CreatedDate: formatTime(u.CreatedDate),
		UpdatedDate: formatTime(u.UpdatedDate),
	}
}

func formatTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

// CreateInput is a new account. Username is stored lowercase by the store.
type CreateInput struct {
	Name         string
	Username     string
	PasswordHash string
	Role         string
}

// ProfilePatch updates only the fields that are non-nil.
type ProfilePatch struct {
	Name     *string
	Username *string
	Active   *bool
	Role     *string
}

// ListFilter is the admin user list. Take and Skip are already bounded.
type ListFilter struct {
	ID             *string
	Username       *string
	Name           *string
	Role           *string
	Active         *bool
	Take           int
	Skip           int
	SortField      string
	SortDescending bool
}

// Page is the admin list response.
type Page struct {
	Count int          `json:"count"`
	Data  []PublicUser `json:"data"`
}

func NewID() string { return uuid.NewString() }

func NormalizeUsername(username string) string {
	return strings.ToLower(username)
}

func ValidRole(role string) bool {
	return role == RoleAdmin || role == RoleMember
}

func ValidID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}
