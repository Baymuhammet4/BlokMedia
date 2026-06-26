package postgres_interface

import (
	"blok/internal/domain"
	"context"
)

type LikeRepository interface {
	Create(ctx context.Context, like domain.Like) error
	List(ctx context.Context, videoID *domain.VideoID, photoID *domain.PhotoID) ([]domain.Like, error)
	Delete(ctx context.Context, likeID int) error
	DeleteByUserID(ctx context.Context, userID domain.UserID) error
	GetByID(ctx context.Context, likeID int) (domain.Like, error)
	ExistsByUserAndMedia(ctx context.Context, userID domain.UserID, videoID *domain.VideoID, photoID *domain.PhotoID) (bool, error)
}
