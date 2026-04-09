package service_interface

import (
	"blok/internal/domain"
	"context"
)

type CommentService interface {
	Create(ctx context.Context, comment domain.Comment) error
	List(ctx context.Context, videoID *domain.VideoID, photoID *domain.PhotoID) ([]domain.Comment, error)
}
