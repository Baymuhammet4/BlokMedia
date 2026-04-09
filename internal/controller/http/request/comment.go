package request

import (
	"blok/internal/domain"

	"github.com/google/uuid"
)

type CreateComment struct {
	VideoID *uuid.UUID `json:"video_id"`
	PhotoID *uuid.UUID `json:"photo_id"`
	Content string     `json:"content"`
}

func (c CreateComment) ToDomain() domain.Comment {
	var videoID domain.VideoID
	var photoID domain.PhotoID

	if c.VideoID != nil {
		videoID = domain.VideoID(*c.VideoID)
	}
	if c.PhotoID != nil {
		photoID = domain.PhotoID(*c.PhotoID)
	}

	return domain.Comment{
		VideoID: videoID,
		PhotoID: photoID,
		Content: c.Content,
	}
}
