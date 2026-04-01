package request

import (
	"blok/internal/domain"
)

type CreateVideo struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	VideURL      string `json:"video_url"`
	ThumbnailURL string `json:"thumbnail_url"`
}

func (c CreateVideo) ToDomain() domain.Video {
	return domain.Video{
		Title:        c.Title,
		Description:  c.Description,
		VideoURL:     c.VideURL,
		ThumbnailURL: c.ThumbnailURL,
	}
}
