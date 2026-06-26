package service_interface

import (
	"blok/internal/domain"
	"context"
)

type LikeService interface {
	Create(ctx context.Context, like domain.Like) error
	Delete(ctx context.Context, likeID int) error
	List(ctx context.Context, videoID *domain.VideoID, photoID *domain.PhotoID) ([]domain.Like, error)
	GetByID(ctx context.Context, likeID int) (domain.Like, error)
}
