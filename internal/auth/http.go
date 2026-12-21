package auth

import (
	"fiber-core-rest/internal/config"
	"fiber-core-rest/internal/httpx"
	"fiber-core-rest/internal/identity"
	"fiber-core-rest/internal/user"

	"github.com/gofiber/fiber/v2"
)

func currentID(c *fiber.Ctx) string {
	principal, _ := c.Locals(identity.LocalKey).(*identity.Principal)
	if principal == nil {
		return ""
	}
	return principal.ID
}

func validateLogin(body loginInput) error {
	return httpx.Collect(
		httpx.RequireString("username", body.Username),
		httpx.RequireString("password", body.Password),
		httpx.MaxStringLength("password", body.Password, config.PasswordMaxLength),
	)
}

func validateRegister(body registerInput) error {
	return httpx.Collect(
		httpx.RequireString("name", body.Name),
		httpx.RequireString("username", body.Username),
		httpx.PasswordLength("password", body.Password, config.PasswordMinLength, config.PasswordMaxLength),
	)
}

func validateRefresh(body refreshInput) error {
	return httpx.Collect(httpx.RequireString("refreshToken", body.RefreshToken))
}

func validateChangeMyPassword(body changeMyPasswordInput) error {
	return httpx.Collect(
		httpx.RequireString("currentPassword", body.CurrentPassword),
		httpx.MaxStringLength("currentPassword", body.CurrentPassword, config.PasswordMaxLength),
		httpx.PasswordLength("newPassword", body.NewPassword, config.PasswordMinLength, config.PasswordMaxLength),
	)
}

func validateChangePassword(body changePasswordInput) error {
	messages := make([]string, 0, 2)
	if body.Where == nil || body.Where.ID == nil || !user.ValidID(*body.Where.ID) {
		messages = append(messages, "where.id must be a UUID")
	}
	if body.Data == nil {
		messages = append(messages, httpx.PasswordLength("data.newPassword", nil, config.PasswordMinLength, config.PasswordMaxLength))
	} else if message := httpx.PasswordLength("data.newPassword", body.Data.NewPassword, config.PasswordMinLength, config.PasswordMaxLength); message != "" {
		messages = append(messages, message)
	}
	return httpx.Collect(messages...)
}
