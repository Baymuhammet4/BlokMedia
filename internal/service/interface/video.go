package service_interface

import (
	"blok/internal/domain"
	"context"
)

type VideoUseCase interface {
	Create(ctx context.Context, video domain.Video) (string, error)
	Get(ctx context.Context, videoID domain.VideoID) (domain.Video, error)
	ListByUserID(ctx context.Context, userID domain.UserID) ([]domain.Video, error)
	ListAll(ctx context.Context) ([]domain.Video, error)
	Delete(ctx context.Context, videoID domain.VideoID) error
}
