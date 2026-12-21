package user

import "github.com/gofiber/fiber/v2"

// Register mounts the user HTTP routes on r.
// requireActive and requireAdmin are injected so this package does not import auth
// (auth already depends on user).
func Register(r fiber.Router, h *Handler, requireActive, requireAdmin fiber.Handler) {
	g := r.Group("/user")
	g.Get("/me", requireActive, h.Me)
	g.Post("/updateMe", requireActive, h.UpdateMe)
	g.Get("/", requireAdmin, h.List)
	g.Post("/createUser", requireAdmin, h.Create)
	g.Post("/updateUser", requireAdmin, h.Update)
	g.Delete("/:id", requireAdmin, h.Delete)
}
