package service_interface

import (
	"blok/internal/domain"
	"context"
)

type VideoUseCase interface {
	Create(ctx context.Context, video domain.Video) (string, error)
}
