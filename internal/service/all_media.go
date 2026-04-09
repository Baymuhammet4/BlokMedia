package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"context"
)

type allMediaUseCase struct {
	psqlStore database.PSQLDBStore
}

func NewAllMediaUseCase(psqlStore database.PSQLDBStore) *allMediaUseCase {
	return &allMediaUseCase{psqlStore: psqlStore}
}

func (a *allMediaUseCase) List(ctx context.Context, userID domain.UserID, limit, offset int) ([]domain.Media, error) {
	return a.psqlStore.MediaRepo().List(ctx, userID, limit, offset)
}
