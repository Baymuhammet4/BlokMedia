package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"context"
	"fmt"
)

type videoUseCase struct {
	psqlStore database.PSQLDBStore
}

func NewVideoUseCase(psqlStore database.PSQLDBStore) *videoUseCase {
	return &videoUseCase{psqlStore: psqlStore}
}

func (v *videoUseCase) Create(ctx context.Context, video domain.Video) (string, error) {
	fmt.Println("create video err", video)
	id, err := v.psqlStore.VideoRepo().Create(ctx, video)
	if err != nil {
		return "", err
	}

	return id.String(), nil
}

func (v *videoUseCase) Get(ctx context.Context, videoID domain.VideoID) (domain.Video, error) {
	return v.psqlStore.VideoRepo().GetByID(ctx, videoID)
}

func (v *videoUseCase) List(ctx context.Context) ([]domain.Video, error) {
	return v.psqlStore.VideoRepo().List(ctx)
}
