package domain

import "time"

type User struct {
	UserID    UserID
	UserPhoto string
	Username  string
	Password  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
