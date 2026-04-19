package postgres_interface

import (
	"blok/internal/domain"
	"context"

	"github.com/google/uuid"
)

type PhotoRepository interface {
	Create(ctx context.Context, photo domain.Photo) (*uuid.UUID, error)
	GetByID(ctx context.Context, photoID domain.PhotoID) (domain.Photo, error)
	List(ctx context.Context) ([]domain.Photo, error)
	ListByUserID(ctx context.Context, userID domain.UserID) ([]domain.Photo, error)
	Delete(ctx context.Context, photoID domain.PhotoID) error
	DeleteByUserID(ctx context.Context, userID domain.UserID) error // TÄZE
}
