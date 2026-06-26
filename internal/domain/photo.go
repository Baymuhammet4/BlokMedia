package domain

import "time"

type Photo struct {
	PhotoID     PhotoID
	UserID      UserID
	Title       string
	Description string
	PhotoURL    string
	LikesCount  int // TÄZE
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
