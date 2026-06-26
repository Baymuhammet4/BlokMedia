package server

import (
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

func (s *Server) MapRoutes(r fiber.Router, h Handler) {
	// users
	users := r.Group("/users")
	users.Post("/register", h.User.Register)
	users.Post("/login", h.User.Login)
	users.Put("/me", s.middleware.AuthMiddleware(), h.User.Update)
	users.Delete("/me", s.middleware.AuthMiddleware(), h.User.Delete)
	users.Get("/me", s.middleware.AuthMiddleware(), h.User.Get)

	// videos
	videos := r.Group("/videos")
	videos.Get("/all", h.Video.ListAllVideos)
	videos.Get("/me", s.middleware.AuthMiddleware(), h.Video.ListMyVideos)
	videos.Get("/:id", h.Video.GetVideo)
	videos.Post("/", s.middleware.AuthMiddleware(), h.Video.CreateVideo)
	videos.Delete("/:id", s.middleware.AuthMiddleware(), h.Video.DeleteVideo)

	// photos
	photos := r.Group("/photos")
	photos.Get("/all", h.Photo.ListAllPhotos)
	photos.Get("/me", s.middleware.AuthMiddleware(), h.Photo.ListMyPhotos)
	photos.Get("/:id", h.Photo.GetPhoto)
	photos.Post("/", s.middleware.AuthMiddleware(), h.Photo.CreatePhoto)
	photos.Delete("/:id", s.middleware.AuthMiddleware(), h.Photo.DeletePhoto)

	// comments
	comments := r.Group("/comments")
	comments.Get("/", h.Comment.ListComments)
	comments.Post("/", s.middleware.AuthMiddleware(), h.Comment.CreateComment)

	// all media
	r.Get("/media", s.middleware.AuthMiddleware(), h.AllMedia.ListAllMedia)

	// likes
	likes := r.Group("/likes")
	likes.Get("/", h.Like.ListLikes)
	likes.Post("/", s.middleware.AuthMiddleware(), h.Like.CreateLike)
	likes.Delete("/:id", s.middleware.AuthMiddleware(), h.Like.DeleteLike)

	// chat böleginde:
	chat := r.Group("/chat")
	chat.Get("/users", s.middleware.AuthMiddleware(), h.Message.GetUsers)
	// WebSocket ugry param ugrundan ÖŇ gelmeli
	chat.Get("/ws", s.middleware.AuthMiddleware(), h.Message.WebSocket, websocket.New(h.Message.HandleWebSocket))
	chat.Get("/:receiver_id", s.middleware.AuthMiddleware(), h.Message.GetConversation)
	chat.Post("/", s.middleware.AuthMiddleware(), h.Message.SendMessage)
}
