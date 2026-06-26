package response

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Video struct {
	VideoID      uuid.UUID `json:"video_id"`
	UserID       uuid.UUID `json:"user_id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	VideoURL     string    `json:"video_url"`
	ThumbnailURL string    `json:"thumbnail_url"`
	LikesCount   int       `json:"likes_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func VideoFromDomain(v domain.Video) Video {
	return Video{
		VideoID:      uuid.UUID(v.VideoID),
		UserID:       uuid.UUID(v.UserID),
		Title:        v.Title,
		Description:  v.Description,
		VideoURL:     v.VideoURL,
		ThumbnailURL: v.ThumbnailURL,
		LikesCount:   v.LikesCount,
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
	}
}
