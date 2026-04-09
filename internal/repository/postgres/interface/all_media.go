package postgres_interface

import (
	"blok/internal/domain"
	"context"
)

type MediaRepository interface {
	List(ctx context.Context, userID domain.UserID, limit, offset int) ([]domain.Media, error)
}
