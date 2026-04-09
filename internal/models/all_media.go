package models

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Media struct {
	MediaID     uuid.UUID `db:"media_id"`
	UserID      uuid.UUID `db:"user_id"`
	Title       string    `db:"title"`
	Description string    `db:"description"`
	MediaURL    string    `db:"media_url"`
	MediaType   string    `db:"media_type"`
	CreatedAt   time.Time `db:"created_at"`
}

func (m Media) ToDomain() domain.Media {
	return domain.Media{
		MediaID:     m.MediaID,
		UserID:      domain.UserID(m.UserID),
		Title:       m.Title,
		Description: m.Description,
		MediaURL:    m.MediaURL,
		MediaType:   m.MediaType,
		CreatedAt:   m.CreatedAt,
	}
}
