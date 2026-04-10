package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"blok/internal/middleware"
	"blok/pkg/utilities"
	"context"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type userUseCase struct {
	psqlStore database.PSQLDBStore
	jwt       middleware.JwtGen
}

func NewUserUseCase(psqlStore database.PSQLDBStore, jwt middleware.JwtGen) *userUseCase {
	return &userUseCase{psqlStore: psqlStore, jwt: jwt}
}

func (u userUseCase) Register(ctx context.Context, user domain.User) (string, error) {
	hashed, err := utilities.HashPassword(user.Password)
	if err != nil {
		fmt.Println("HASH ERROR:", err) // debug
		return "", err
	}

	user.Password = hashed

	id, err := u.psqlStore.UserRepo().Create(ctx, user)
	if err != nil {
		fmt.Println("DB ERROR:", err) // debug
		return "", err
	}

	token, err := u.jwt.GenerateJWT(id.String())
	if err != nil {
		fmt.Println("JWT ERROR:", err) // debug
	}
	return token, err
}

func (u *userUseCase) Login(ctx context.Context, user domain.User) (string, error) {
	existing, err := u.psqlStore.UserRepo().GetByUsername(ctx, user.Username)
	if err != nil {
		return "", err
	}

	if !utilities.VerifyPassword(existing.Password, user.Password) {
		return "", errors.New("invalid password")
	}

	return u.jwt.GenerateJWT(uuid.UUID(existing.UserID).String())
}

func (u *userUseCase) Update(ctx context.Context, userID domain.UserID, user domain.User) error {
	if user.OldPassword != "" {
		existing, err := u.psqlStore.UserRepo().GetByID(ctx, userID)
		if err != nil {
			return err
		}
		if !utilities.VerifyPassword(existing.Password, user.OldPassword) {
			return fiber.NewError(fiber.StatusBadRequest, "invalid old password")
		}
		if user.NewPassword != "" {
			hashed, err := utilities.HashPassword(user.NewPassword)
			if err != nil {
				return err
			}
			user.Password = hashed
		}
	}
	return u.psqlStore.UserRepo().Update(ctx, userID, user)
}

func (u *userUseCase) Delete(ctx context.Context, userID domain.UserID) error {
	return u.psqlStore.UserRepo().Delete(ctx, userID)
}

func (u *userUseCase) Get(ctx context.Context, userID domain.UserID) (domain.User, error) {
	return u.psqlStore.UserRepo().GetByID(ctx, userID)
}
