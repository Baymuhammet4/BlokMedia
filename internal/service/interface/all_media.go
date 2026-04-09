package service_interface

import (
	"blok/internal/domain"
	"context"
)

type AllMediaService interface {
	List(ctx context.Context, userID domain.UserID, limit, offset int) ([]domain.Media, error)
}
