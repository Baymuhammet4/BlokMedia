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
	videoUC := service.NewVideoUseCase(s.psqlStore)
	photoUC := service.NewPhotoUseCase(s.psqlStore)
	commentUC := service.NewCommentUseCase(s.psqlStore)
	allMediaUC := service.NewAllMediaUseCase(s.psqlStore)
	// init handlers.
	userController := v0.NewUserController(userUC)
	videoController := v0.NewVideoController(videoUC)
	photoController := v0.NewPhotoController(photoUC)
	commentController := v0.NewCommentController(commentUC)
	allMediaController := v0.NewAllMediaController(allMediaUC)
	// v0 group.
	v0 := s.server.Group("/api/v0")

	// init routes.
	s.MapRoutes(v0, Handler{
		User:     userController,
		Video:    videoController,
		Photo:    photoController,
		Comment:  commentController,
		AllMedia: allMediaController,
	})
}
