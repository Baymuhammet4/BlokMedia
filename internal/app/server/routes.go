package server

import (
	v0_interface "blok/internal/controller/http/v0/interface"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	User     v0_interface.UserController
	Video    v0_interface.VideoController
	Photo    v0_interface.PhotoController
	Comment  v0_interface.CommentController
	AllMedia v0_interface.AllMediaController
	Like     v0_interface.LikeController
}

func (s *Server) MapRoutes(r fiber.Router, h Handler) {
	{
		// users.
		users := r.Group("/users")
		users.Post("/register", h.User.Register)
		users.Post("/login", h.User.Login)
		users.Put("/me", s.middleware.AuthMiddleware(), h.User.Update)
		users.Delete("/me", s.middleware.AuthMiddleware(), h.User.Delete)
		users.Get("/me", s.middleware.AuthMiddleware(), h.User.Get)

		// public videos.
		videos := r.Group("/videos")
		videos.Get("/:id", h.Video.GetVideo)
		videos.Get("/", h.Video.ListVideo)
		// public photos.
		photos := r.Group("/photos")
		photos.Get("/:id", h.Photo.GetPhoto)
		photos.Get("/", h.Photo.ListPhoto)

		// public comments.
		comments := r.Group("/comments")
		comments.Get("/", h.Comment.ListComments)
		comments.Post("/", s.middleware.AuthMiddleware(), h.Comment.CreateComment)

		// public all media.
		r.Get("/media", s.middleware.AuthMiddleware(), h.AllMedia.ListAllMedia)

		// private videos.
		videos.Post("/", s.middleware.AuthMiddleware(), h.Video.CreateVideo)
		videos.Delete("/:id", s.middleware.AuthMiddleware(), h.Video.DeleteVideo)
		// private photos.
		photos.Post("/", s.middleware.AuthMiddleware(), h.Photo.CreatePhoto)
		photos.Delete("/:id", s.middleware.AuthMiddleware(), h.Photo.DeletePhoto)

		// likes.
		likes := r.Group("/likes")
		likes.Post("/", s.middleware.AuthMiddleware(), h.Like.CreateLike)
		likes.Delete("/", s.middleware.AuthMiddleware(), h.Like.DeleteLike)

	}
}
