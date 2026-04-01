package models

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `db:"user_id"`
	Username  string    `db:"username"`
	UserPhoto string    `db:"user_photo"`
	Passsword string    `db:"password"`
	Email     string    `db:"email"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (u User) ToDomain() domain.User {
	return domain.User{
		UserID:    domain.UserID(u.ID),
		UserPhoto: u.UserPhoto,
		Username:  u.Username,
		Password:  u.Passsword,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
