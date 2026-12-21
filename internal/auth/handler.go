package auth

import (
	"fiber-core-rest/internal/httpx"

	"github.com/gofiber/fiber/v2"
)

// Handler is the HTTP edge of the auth module.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// LogIn godoc
// @Summary Login user
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body loginInput true "credentials"
// @Success 201 {object} Tokens
// @Failure 400 {object} httpx.APIError
// @Failure 429 {object} httpx.APIError
// @Router /auth/logIn [post]
func (h *Handler) LogIn(c *fiber.Ctx) error {
	var body loginInput
	if err := httpx.Decode(c, &body); err != nil {
		return err
	}
	if err := validateLogin(body); err != nil {
		return err
	}
	tokens, err := h.service.LogIn(c.UserContext(), *body.Username, *body.Password)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(tokens)
}

// Register godoc
// @Summary Register a new member account
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body registerInput true "registration"
// @Success 201 {object} Tokens
// @Failure 400 {object} httpx.APIError
// @Failure 429 {object} httpx.APIError
// @Router /auth/register [post]
func (h *Handler) Register(c *fiber.Ctx) error {
	var body registerInput
	if err := httpx.Decode(c, &body); err != nil {
		return err
	}
	if err := validateRegister(body); err != nil {
		return err
	}
	tokens, err := h.service.Register(c.UserContext(), *body.Name, *body.Username, *body.Password)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(tokens)
}

// Logout godoc
// @Summary Logout user
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 201 {object} Success
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Router /auth/logout [post]
func (h *Handler) Logout(c *fiber.Ctx) error {
	result, err := h.service.Logout(c.UserContext(), currentID(c))
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

// ChangePassword godoc
// @Summary Update user password
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body changePasswordInput true "admin password change"
// @Success 200 {object} Success
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Failure 403 {object} httpx.APIError
// @Router /auth/changePassword [patch]
func (h *Handler) ChangePassword(c *fiber.Ctx) error {
	var body changePasswordInput
	if err := httpx.Decode(c, &body); err != nil {
		return err
	}
	if err := validateChangePassword(body); err != nil {
		return err
	}
	result, err := h.service.ChangePassword(c.UserContext(), *body.Where.ID, *body.Data.NewPassword)
	if err != nil {
		return err
	}
	return c.JSON(result)
}

// ChangeMyPassword godoc
// @Summary Change the current user's password
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body changeMyPasswordInput true "password change"
// @Success 200 {object} Success
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Router /auth/changeMyPassword [patch]
func (h *Handler) ChangeMyPassword(c *fiber.Ctx) error {
	var body changeMyPasswordInput
	if err := httpx.Decode(c, &body); err != nil {
		return err
	}
	if err := validateChangeMyPassword(body); err != nil {
		return err
	}
	result, err := h.service.ChangeMyPassword(c.UserContext(), currentID(c), *body.CurrentPassword, *body.NewPassword)
	if err != nil {
		return err
	}
	return c.JSON(result)
}

// Refresh godoc
// @Summary Refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body refreshInput true "refresh token"
// @Success 201 {object} Tokens
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Failure 429 {object} httpx.APIError
// @Router /auth/refreshToken [post]
func (h *Handler) Refresh(c *fiber.Ctx) error {
	var body refreshInput
	if err := httpx.Decode(c, &body); err != nil {
		return err
	}
	if err := validateRefresh(body); err != nil {
		return err
	}
	tokens, err := h.service.Refresh(c.UserContext(), *body.RefreshToken)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(tokens)
}
