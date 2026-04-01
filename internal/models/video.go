package models

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Video struct {
	ID           uuid.UUID `db:"video_id"`
	UserID       uuid.UUID `db:"user_id"`
	Title        string    `db:"title"`
	Description  string    `db:"description"`
	VideoURL     string    `db:"video_url"`
	ThumbnailURL string    `db:"thumbnail_url"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

func (v Video) ToDomain() domain.Video {
	return domain.Video{
		VideoID:      domain.VideoID(v.ID),
		UserID:       domain.UserID(v.UserID),
		Title:        v.Title,
		Description:  v.Description,
		VideoURL:     v.VideoURL,
		ThumbnailURL: v.ThumbnailURL,
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
	}
}
