package postgres_interface

import (
	"blok/internal/domain"
	"context"

	"github.com/google/uuid"
)

type VideoRepository interface {
	Create(ctx context.Context, video domain.Video) (*uuid.UUID, error)
	GetByID(ctx context.Context, videoID domain.VideoID) (domain.Video, error)
	List(ctx context.Context) ([]domain.Video, error)
	Delete(ctx context.Context, videoID domain.VideoID) error
}
