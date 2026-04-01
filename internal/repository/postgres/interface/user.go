package postgres_interface

import (
	"blok/internal/domain"
	"context"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) (*uuid.UUID, error)
	GetByUsername(ctx context.Context, username string) (domain.User, error)
	Update(ctx context.Context, userID domain.UserID, user domain.User) error
	Delete(ctx context.Context, userID domain.UserID) error
	GetByID(ctx context.Context, ID domain.UserID) (domain.User, error)
}
