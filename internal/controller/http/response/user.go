package response

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	UserPhoto string    `json:"user_photo"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

func UserFromDomain(u domain.User) User {
	return User{
		ID:        uuid.UUID(u.UserID),
		Username:  u.Username,
		UserPhoto: u.UserPhoto,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
