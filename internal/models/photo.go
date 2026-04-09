package models

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Photo struct {
	ID          uuid.UUID `db:"photo_id"`
	UserID      uuid.UUID `db:"user_id"`
	Title       string    `db:"title"`
	Description string    `db:"description"`
	PhotoURL    string    `db:"photo_url"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func (p Photo) ToDomain() domain.Photo {
	return domain.Photo{
		PhotoID:     domain.PhotoID(p.ID),
		UserID:      domain.UserID(p.UserID),
		Title:       p.Title,
		Description: p.Description,
		PhotoURL:    p.PhotoURL,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
