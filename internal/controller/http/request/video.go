package request

import (
	"blok/internal/domain"
)

type CreateVideo struct {
	UserID       domain.UserID `json:"user_id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	VideoURL     string        `json:"video_url"`
	ThumbnailURL string        `json:"thumbnail_url"`
}

func (c CreateVideo) ToDomain() domain.Video {
	return domain.Video{
		UserID:       domain.UserID(c.UserID),
		Title:        c.Title,
		Description:  c.Description,
		VideoURL:     c.VideoURL,
		ThumbnailURL: c.ThumbnailURL,
	}
}
