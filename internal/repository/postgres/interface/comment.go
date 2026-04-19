package postgres_interface

import (
	"blok/internal/domain"
	"context"
)

type CommentRepository interface {
	Create(ctx context.Context, comment domain.Comment) error
	List(ctx context.Context, videoID *domain.VideoID, photoID *domain.PhotoID) ([]domain.Comment, error)
	DeleteByUserID(ctx context.Context, userID domain.UserID) error // TÄZE
}
