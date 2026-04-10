package service_interface

import (
	"blok/internal/domain"
	"context"
)

type VideoUseCase interface {
	Create(ctx context.Context, video domain.Video) (string, error)
	Get(ctx context.Context, videoID domain.VideoID) (domain.Video, error)
	List(ctx context.Context) ([]domain.Video, error)
	Delete(ctx context.Context, videoID domain.VideoID) error
}
