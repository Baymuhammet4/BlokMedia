package response

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Photo struct {
	PhotoID     uuid.UUID `json:"photo_id"`
	UserID      uuid.UUID `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	PhotoURL    string    `json:"photo_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func PhotoFromDomain(p domain.Photo) Photo {
	return Photo{
		PhotoID:     uuid.UUID(p.PhotoID),
		UserID:      uuid.UUID(p.UserID),
		Title:       p.Title,
		Description: p.Description,
		PhotoURL:    p.PhotoURL,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
