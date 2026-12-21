package user

import (
	"fiber-core-rest/internal/httpx"

	"github.com/gofiber/fiber/v2"
)

// Handler is the HTTP edge of the user module.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Me godoc
// @Summary Get my information
// @Tags User
// @Produce json
// @Security BearerAuth
// @Success 200 {object} PublicUser
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Router /user/me [get]
func (h *Handler) Me(c *fiber.Ctx) error {
	user, err := h.service.Me(c.UserContext(), principalID(c))
	if err != nil {
		return err
	}
	return c.JSON(user)
}

// UpdateMe godoc
// @Summary Update my own profile
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body updateMeInput true "profile fields"
// @Success 201 {object} PublicUser
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Router /user/updateMe [post]
func (h *Handler) UpdateMe(c *fiber.Ctx) error {
	var body updateMeInput
	if err := httpx.Decode(c, &body); err != nil {
		return err
	}
	user, err := h.service.UpdateMe(c.UserContext(), principalID(c), body.Name, body.Username)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(user)
}

// Create godoc
// @Summary Create new user
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body createInput true "new user"
// @Success 201 {object} PublicUser
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Failure 403 {object} httpx.APIError
// @Router /user/createUser [post]
func (h *Handler) Create(c *fiber.Ctx) error {
	var body createInput
	if err := httpx.Decode(c, &body); err != nil {
		return err
	}
	if err := validateCreate(body); err != nil {
		return err
	}
	user, err := h.service.Create(c.UserContext(), *body.Name, *body.Username, *body.Password, *body.Role)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(user)
}

// List godoc
// @Summary List users
// @Tags User
// @Produce json
// @Security BearerAuth
// @Param id query string false "UUID filter"
// @Param username query string false "username contains"
// @Param name query string false "name contains"
// @Param role query string false "Admin or Member"
// @Param active query boolean false "active filter"
// @Param take query int false "page size 0-200" default(10)
// @Param skip query int false "offset" default(0)
// @Param sortField query string false "sort column"
// @Param sortDescending query boolean false "sort direction" default(true)
// @Success 200 {object} Page
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Failure 403 {object} httpx.APIError
// @Router /user [get]
func (h *Handler) List(c *fiber.Ctx) error {
	filter, err := parseListQuery(c)
	if err != nil {
		return err
	}
	page, err := h.service.List(c.UserContext(), filter)
	if err != nil {
		return err
	}
	return c.JSON(page)
}

// Update godoc
// @Summary Update user
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body updateUserInput true "where + data"
// @Success 201 {object} PublicUser
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Failure 403 {object} httpx.APIError
// @Router /user/updateUser [post]
func (h *Handler) Update(c *fiber.Ctx) error {
	var body updateUserInput
	if err := httpx.Decode(c, &body); err != nil {
		return err
	}
	if err := validateUpdate(body); err != nil {
		return err
	}
	patch := ProfilePatch{Name: body.Data.Name, Username: body.Data.Username, Active: body.Data.Active, Role: body.Data.Role}
	user, err := h.service.Update(c.UserContext(), *body.Where.ID, patch)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(user)
}

// Delete godoc
// @Summary Soft-delete a user
// @Tags User
// @Produce json
// @Security BearerAuth
// @Param id path string true "user UUID"
// @Success 200 {object} deleteSuccess
// @Failure 400 {object} httpx.APIError
// @Failure 401 {object} httpx.APIError
// @Failure 403 {object} httpx.APIError
// @Router /user/{id} [delete]
func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if !ValidID(id) {
		return &httpx.ValidationError{Message: "Validation failed (uuid is expected)"}
	}
	if err := h.service.Delete(c.UserContext(), id); err != nil {
		return err
	}
	return c.JSON(deleteSuccess{Success: true})
}
