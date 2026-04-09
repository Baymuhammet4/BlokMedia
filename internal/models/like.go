package models

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Like struct {
	LikeID    int       `db:"like_id"`
	UserID    uuid.UUID `db:"user_id"`
	VideoID   uuid.UUID `db:"video_id"`
	PhotoID   uuid.UUID `db:"photo_id"`
	CreatedAt time.Time `db:"created_at"`
}

func (l Like) ToDomain() domain.Like {
	return domain.Like{
		LikeID:    l.LikeID,
		UserID:    domain.UserID(l.UserID),
		VideoID:   domain.VideoID(l.VideoID),
		PhotoID:   domain.PhotoID(l.PhotoID),
		CreatedAt: l.CreatedAt,
	}
}
