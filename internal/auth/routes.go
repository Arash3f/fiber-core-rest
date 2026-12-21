package auth

import (
	"fiber-core-rest/internal/user"

	"github.com/gofiber/fiber/v2"
)

// Register mounts the auth HTTP routes on r.
// throttle is applied to public credential endpoints (login/register/refresh).
func Register(r fiber.Router, h *Handler, store user.Store, throttle fiber.Handler) {
	g := r.Group("/auth")
	g.Post("/logIn", throttle, h.LogIn)
	g.Post("/register", throttle, h.Register)
	g.Post("/refreshToken", throttle, h.Refresh)
	g.Post("/logout", RequireActive(store), h.Logout)
	g.Patch("/changePassword", RequireAdmin(store), h.ChangePassword)
	g.Patch("/changeMyPassword", RequireActive(store), h.ChangeMyPassword)
}
