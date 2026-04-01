package postgres_interface

import (
	"blok/internal/domain"
	"context"

	"github.com/google/uuid"
)

type VideoRepository interface {
	Create(ctx context.Context, video domain.Video) (*uuid.UUID, error)
}
