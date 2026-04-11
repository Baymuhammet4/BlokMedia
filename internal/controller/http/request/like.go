package request

import (
	"blok/internal/domain"

	"github.com/google/uuid"
)

type CreateLike struct {
	VideoID *uuid.UUID `json:"video_id"`
	PhotoID *uuid.UUID `json:"photo_id"`
}

func (c CreateLike) ToDomain() domain.Like {
	var videoID domain.VideoID
	var photoID domain.PhotoID

	if c.VideoID != nil {
		videoID = domain.VideoID(*c.VideoID)
	}
	if c.PhotoID != nil {
		photoID = domain.PhotoID(*c.PhotoID)
	}

	return domain.Like{
		VideoID: videoID,
		PhotoID: photoID,
	}
}
