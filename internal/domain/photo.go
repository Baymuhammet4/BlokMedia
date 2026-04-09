package domain

import "time"

type Photo struct {
	PhotoID     PhotoID
	UserID      UserID
	Title       string
	Description string
	PhotoURL    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
