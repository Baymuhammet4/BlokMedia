package domain

import (
	"time"

	"github.com/google/uuid"
)

type Media struct {
	MediaID     uuid.UUID
	UserID      UserID
	Title       string
	Description string
	MediaURL    string
	MediaType   string
	CreatedAt   time.Time
}
