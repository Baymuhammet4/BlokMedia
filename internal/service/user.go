package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"blok/internal/middleware"
	"blok/pkg/utilities"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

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
	// Eger täze password berlen bolsa, köne password barla we hashle
	if user.NewPassword != "" {
		existing, err := u.psqlStore.UserRepo().GetByID(ctx, userID)
		if err != nil {
			return err
		}

		if !utilities.VerifyPassword(existing.Password, user.OldPassword) {
			return fiber.NewError(fiber.StatusBadRequest, "invalid old password")
		}

		hashed, err := utilities.HashPassword(user.NewPassword)
		if err != nil {
			return err
		}
		user.Password = hashed
	}

	// Eger NewPassword ýok bolsa, password üýtgemez
	// User.Password boş galarsa, repository-de CASE bilen işlenmeli

	return u.psqlStore.UserRepo().Update(ctx, userID, user)
}

func (u *userUseCase) Delete(ctx context.Context, userID domain.UserID) error {
	return u.psqlStore.WithTransaction(ctx, func(tx database.PSQLDBStore) error {
		// 1. Ulanyjynyň videolaryny al we faýllary poz
		videos, err := tx.VideoRepo().ListByUserID(ctx, userID)
		if err != nil {
			return err
		}
		for _, v := range videos {
			if v.VideoURL != "" {
				cleanPath := strings.TrimPrefix(v.VideoURL, "/")
				os.Remove(cleanPath) // error-ny barlama, faýl ýok bolsa gowy
			}
			if v.ThumbnailURL != "" {
				cleanPath := strings.TrimPrefix(v.ThumbnailURL, "/")
				os.Remove(cleanPath)
			}
		}
		if err := tx.VideoRepo().DeleteByUserID(ctx, userID); err != nil {
			return err
		}

		// 2. Ulanyjynyň suratlaryny al we faýllary poz
		photos, err := tx.PhotoRepo().ListByUserID(ctx, userID)
		if err != nil {
			return err
		}
		for _, p := range photos {
			if p.PhotoURL != "" {
				cleanPath := strings.TrimPrefix(p.PhotoURL, "/")
				os.Remove(cleanPath)
			}
		}
		if err := tx.PhotoRepo().DeleteByUserID(ctx, userID); err != nil {
			return err
		}

		// 3. Ulanyjynyň profil suratyny poz
		user, err := tx.UserRepo().GetByID(ctx, userID)
		if err == nil && user.UserPhoto != "" {
			cleanPath := strings.TrimPrefix(user.UserPhoto, "/")
			os.Remove(cleanPath)
		}

		// 4. Comments we likes poz
		if err := tx.CommentRepo().DeleteByUserID(ctx, userID); err != nil {
			return err
		}
		if err := tx.LikeRepo().DeleteByUserID(ctx, userID); err != nil {
			return err
		}

		// 5. User-i poz
		return tx.UserRepo().Delete(ctx, userID)
	})
}

func (u *userUseCase) Get(ctx context.Context, userID domain.UserID) (domain.User, error) {
	return u.psqlStore.UserRepo().GetByID(ctx, userID)
}
