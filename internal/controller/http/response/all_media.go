package response

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type AllMedia struct {
	MediaID     uuid.UUID `json:"media_id"`
	UserID      uuid.UUID `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	MediaURL    string    `json:"media_url"`
	MediaType   string    `json:"media_type"`
	LikesCount  int       `json:"likes_count"` // TÄZE
	CreatedAt   time.Time `json:"created_at"`
}

func AllMediaFromDomain(a domain.Media, likesCount int) AllMedia {
	return AllMedia{
		MediaID:     a.MediaID,
		UserID:      uuid.UUID(a.UserID),
		Title:       a.Title,
		Description: a.Description,
		MediaURL:    a.MediaURL,
		MediaType:   a.MediaType,
		LikesCount:  likesCount,
		CreatedAt:   a.CreatedAt,
	}
}
