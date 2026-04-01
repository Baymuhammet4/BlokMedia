package server

import (
	v0_interface "blok/internal/controller/http/v0/interface"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	User v0_interface.UserController
}

func (s *Server) MapRoutes(r fiber.Router, h Handler) {
	{
		// users.
		users := r.Group("/users")
		users.Post("/register", h.User.Register)
		users.Post("/login", h.User.Login)
		users.Put("/me", h.User.Update)
		users.Delete("/me", s.middleware.AuthMiddleware(), h.User.Delete)

		// public categories.

		// public banners.

		// public products.

		// public collections.

		// private categories.

		// private banners.

		// admin features.

		// products.

		// collections.

		// users.
	}
}
