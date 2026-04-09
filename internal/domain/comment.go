package domain

import "time"

type Comment struct {
	CommentID int
	VideoID   VideoID
	PhotoID   PhotoID
	UserID    UserID
	Content   string
	CreatedAt time.Time
}
