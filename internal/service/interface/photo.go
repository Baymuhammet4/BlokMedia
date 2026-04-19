package service_interface

import (
	"blok/internal/domain"
	"context"
)

type PhotoUseCase interface {
	Create(ctx context.Context, photo domain.Photo) (string, error)
	Get(ctx context.Context, photoID domain.PhotoID) (domain.Photo, error)
	List(ctx context.Context) ([]domain.Photo, error)
	ListByUserID(ctx context.Context, userID domain.UserID) ([]domain.Photo, error)
	Delete(ctx context.Context, photoID domain.PhotoID) error
}
