package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"context"
)

type likeUseCase struct {
	psqlStore database.PSQLDBStore
}

func NewLikeUseCase(psqlStore database.PSQLDBStore) *likeUseCase {
	return &likeUseCase{psqlStore: psqlStore}
}

func (l *likeUseCase) Create(ctx context.Context, like domain.Like) error {
	return l.psqlStore.LikeRepo().Create(ctx, like)
}

func (l *likeUseCase) Delete(ctx context.Context, likeID int) error {
	return l.psqlStore.LikeRepo().Delete(ctx, likeID)
}

func (l *likeUseCase) List(ctx context.Context, videoID *domain.VideoID, photoID *domain.PhotoID) ([]domain.Like, error) {
	return l.psqlStore.LikeRepo().List(ctx, videoID, photoID)
}
