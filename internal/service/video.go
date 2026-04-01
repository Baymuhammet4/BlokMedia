package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"context"
)

type videoUseCase struct {
	psqlStore database.PSQLDBStore
}

func NewVideoUseCase(psqlStore database.PSQLDBStore) *videoUseCase {
	return &videoUseCase{psqlStore: psqlStore}
}

func (v *videoUseCase) Create(ctx context.Context, video domain.Video) (string, error) {
	id, err := v.psqlStore.VideoRepo().Create(ctx, video)
	if err != nil {
		return "", err
	}

	return id.String(), nil
}
