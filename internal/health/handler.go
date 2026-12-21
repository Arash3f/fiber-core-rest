package health

import (
	"context"
	"time"

	"fiber-core-rest/internal/errx"
	"fiber-core-rest/internal/httpx"

	"github.com/gofiber/fiber/v2"
)

// Checker is the database readiness probe.
type Checker interface {
	Ping(ctx context.Context) error
}

// Handler serves GET /health.
type Handler struct {
	checker Checker
}

// checkResponse is the GET /health success body (also used by swag).
type checkResponse struct {
	Status    string `json:"status"`
	Database  string `json:"database"`
	Timestamp string `json:"timestamp"`
}

// apiError aliases httpx.APIError so swag comments resolve without a dummy var.
type apiError = httpx.APIError

func NewHandler(checker Checker) *Handler {
	return &Handler{checker: checker}
}

// Check godoc
// @Summary Health check
// @Tags Health
// @Produce json
// @Success 200 {object} checkResponse
// @Failure 503 {object} apiError
// @Router /health [get]
func (h *Handler) Check(c *fiber.Ctx) error {
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	if err := h.checker.Ping(c.UserContext()); err != nil {
		return errx.ServiceUnavailable(fiber.Map{
			"status":    "error",
			"database":  "down",
			"timestamp": timestamp,
		})
	}
	return c.JSON(checkResponse{
		Status:    "ok",
		Database:  "ok",
		Timestamp: timestamp,
	})
}
