package auth

import (
	"errors"

	"fiber-core-rest/internal/identity"
	"fiber-core-rest/internal/token"
	"fiber-core-rest/internal/user"

	"github.com/gofiber/fiber/v2"
)

// OptionalAccessToken verifies a bearer access token when one is present.
// A missing, invalid, or refresh token leaves the request anonymous. It never rejects.
func OptionalAccessToken(tokens *token.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := bearer(c.Get(fiber.HeaderAuthorization))
		if raw == "" {
			return c.Next()
		}
		claims, err := tokens.Parse(raw, token.TypeAccess)
		if err != nil {
			return c.Next()
		}
		c.Locals(identity.LocalKey, &identity.Principal{ID: claims.ID, Username: claims.Username})
		return c.Next()
	}
}

// RequireActive allows the request only when the access token belongs to an active user.
func RequireActive(store user.Store) fiber.Handler {
	return func(c *fiber.Ctx) error {
		principal, _ := c.Locals(identity.LocalKey).(*identity.Principal)
		if principal == nil {
			return UserIsNotAuthorized
		}
		account, err := store.FindByID(c.UserContext(), principal.ID)
		if errors.Is(err, user.ErrNotFound) || (err == nil && !account.Active) {
			return UserIsNotAuthorized
		}
		if err != nil {
			return err
		}
		return c.Next()
	}
}

// RequireAdmin allows the request only for an active admin.
// An inactive admin is forbidden, matching the Nest guard, so deactivation takes effect immediately.
func RequireAdmin(store user.Store) fiber.Handler {
	return func(c *fiber.Ctx) error {
		principal, _ := c.Locals(identity.LocalKey).(*identity.Principal)
		if principal == nil {
			return UserIsNotAuthorized
		}
		account, err := store.FindByID(c.UserContext(), principal.ID)
		if errors.Is(err, user.ErrNotFound) || (err == nil && (!account.Active || account.Role != user.RoleAdmin)) {
			return AccessDenied
		}
		if err != nil {
			return err
		}
		return c.Next()
	}
}

func bearer(header string) string {
	header = trim(header)
	if header == "" {
		return ""
	}
	parts := fields(header)
	if len(parts) == 1 {
		return parts[0]
	}
	if len(parts) == 2 && (eqFold(parts[0], "bearer") || eqFold(parts[0], "jwt")) {
		return parts[1]
	}
	return ""
}

func trim(s string) string {
	i, j := 0, len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n' || s[j-1] == '\r') {
		j--
	}
	return s[i:j]
}

func fields(s string) []string {
	out := make([]string, 0, 2)
	start := -1
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}

func eqFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
