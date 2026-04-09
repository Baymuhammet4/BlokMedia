package response

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Comment struct {
	CommentID int       `json:"comment_id"`
	VideoID   uuid.UUID `json:"video_id,omitempty"`
	PhotoID   uuid.UUID `json:"photo_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Content   string    `json:"content"`
}

func CommentFromDomain(c domain.Comment) Comment {
	return Comment{
		CommentID: c.CommentID,
		VideoID:   uuid.UUID(c.VideoID),
		PhotoID:   uuid.UUID(c.PhotoID),
		CreatedAt: c.CreatedAt,
		Content:   c.Content,
	}
}
