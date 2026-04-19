package postgres_interface

import (
	"blok/internal/domain"
	"context"

	"github.com/google/uuid"
)

type VideoRepository interface {
	Create(ctx context.Context, video domain.Video) (*uuid.UUID, error)
	GetByID(ctx context.Context, videoID domain.VideoID) (domain.Video, error)
	ListByUserID(ctx context.Context, userID domain.UserID) ([]domain.Video, error)
	ListAll(ctx context.Context) ([]domain.Video, error)
	Delete(ctx context.Context, videoID domain.VideoID) error
	DeleteByUserID(ctx context.Context, userID domain.UserID) error // TÄZE
}
