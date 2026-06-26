package server

import (
	v0 "blok/internal/controller/http/v0"
	v0_interface "blok/internal/controller/http/v0/interface"
	"blok/internal/service"
)

type Handler struct {
	User     v0_interface.UserController
	Video    v0_interface.VideoController
	Photo    v0_interface.PhotoController
	Comment  v0_interface.CommentController
	AllMedia v0_interface.AllMediaController
	Like     v0_interface.LikeController
	Message  v0_interface.MessageController
}

func (s *Server) MapHandlers() {
	// Initialize use cases
	userUC := service.NewUserUseCase(s.psqlStore, &s.middleware)
	videoUC := service.NewVideoUseCase(s.psqlStore)
	photoUC := service.NewPhotoUseCase(s.psqlStore)
	commentUC := service.NewCommentUseCase(s.psqlStore)
	allMediaUC := service.NewAllMediaUseCase(s.psqlStore)
	likeUC := service.NewLikeUseCase(s.psqlStore)
	messageUC := service.NewMessageUseCase(s.psqlStore, s.wsManager)

	// Use existing likeCountService from server
	likeCountService := s.likeCountService

	// Initialize controllers
	userController := v0.NewUserController(userUC)
	videoController := v0.NewVideoController(videoUC, likeCountService)
	photoController := v0.NewPhotoController(photoUC, likeCountService)
	commentController := v0.NewCommentController(commentUC)
	allMediaController := v0.NewAllMediaController(allMediaUC, likeCountService)
	likeController := v0.NewLikeController(likeUC, likeCountService)
	messageController := v0.NewMessageController(messageUC, s.wsManager)

	// API v0 group
	v0Group := s.server.Group("/api/v0")

	// Map routes
	s.MapRoutes(v0Group, Handler{
		User:     userController,
		Video:    videoController,
		Photo:    photoController,
		Comment:  commentController,
		AllMedia: allMediaController,
		Like:     likeController,
		Message:  messageController,
	})
}
