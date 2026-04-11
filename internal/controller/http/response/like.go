package response

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Like struct {
	LikeID    int       `json:"like_id"`
	UserID    uuid.UUID `json:"user_id"`
	VideoID   uuid.UUID `json:"video_id,omitempty"`
	PhotoID   uuid.UUID `json:"photo_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func LikeFromDomain(l domain.Like) Like {
	return Like{
		LikeID:    l.LikeID,
		UserID:    uuid.UUID(l.UserID),
		VideoID:   uuid.UUID(l.VideoID),
		PhotoID:   uuid.UUID(l.PhotoID),
		CreatedAt: l.CreatedAt,
	}
}
