package request

import (
	"blok/internal/domain"
)

type CreatePhoto struct {
	UserID      domain.UserID `json:"user_id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	PhotoURL    string        `json:"photo_url"`
}

func (c CreatePhoto) ToDomain() domain.Photo {
	return domain.Photo{
		UserID:      domain.UserID(c.UserID),
		Title:       c.Title,
		Description: c.Description,
		PhotoURL:    c.PhotoURL,
	}
}
