package server

import (
	v0 "blok/internal/controller/http/v0"
	"blok/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func (s *Server) MapHandlers() {
	// ✅ CORS iň BAŞDA bolmaly - hemme zatdan öň!
	s.server.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Request-ID, Content-Length",
		AllowMethods:     "GET,HEAD,PUT,PATCH,POST,DELETE,OPTIONS",
		AllowCredentials: false,
	}))

	s.server.Get("/ping", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "successfully worked",
		})
	})

	// init usecases.
	userUC := service.NewUserUseCase(s.psqlStore, &s.middleware)
	// init handlers.
	userController := v0.NewUserController(userUC)
	// v0 group.
	v0 := s.server.Group("/api/v0")

	// init routes.
	s.MapRoutes(v0, Handler{
		User: userController,
	})
}
