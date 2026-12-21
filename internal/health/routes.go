package health

import "github.com/gofiber/fiber/v2"

// Register mounts the health HTTP routes on r.
func Register(r fiber.Router, h *Handler) {
	r.Get("/health", h.Check)
}
