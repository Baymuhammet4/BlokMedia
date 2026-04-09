package service_interface

import (
	"blok/internal/domain"
	"context"
)

type UserUseCase interface {
	Register(ctx context.Context, user domain.User) (string, error)
	Login(ctx context.Context, user domain.User) (string, error)
	Update(ctx context.Context, userID domain.UserID, user domain.User) error
	Delete(ctx context.Context, userID domain.UserID) error
	Get(ctx context.Context, userID domain.UserID) (domain.User, error)
}
