package models

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Comment struct {
	CommentID int       `db:"comment_id"`
	VideoID   uuid.UUID `db:"video_id"`
	PhotoID   uuid.UUID `db:"photo_id"`
	UserID    uuid.UUID `db:"user_id"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
}

func (c *Comment) ToDomain() domain.Comment {
	return domain.Comment{
		CommentID: c.CommentID,
		VideoID:   domain.VideoID(c.VideoID),
		PhotoID:   domain.PhotoID(c.PhotoID),
		UserID:    domain.UserID(c.UserID),
		Content:   c.Content,
		CreatedAt: c.CreatedAt,
	}
}
