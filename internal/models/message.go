package models

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Message struct {
	MessageID  int       `db:"message_id"`
	SenderID   uuid.UUID `db:"sender_id"`
	ReceiverID uuid.UUID `db:"receiver_id"`
	Content    string    `db:"content"`
	IsRead     bool      `db:"is_read"`
	CreatedAt  time.Time `db:"created_at"`
}

func (m Message) ToDomain() domain.Message {
	return domain.Message{
		MessageID:  m.MessageID,
		SenderID:   domain.UserID(m.SenderID),
		ReceiverID: domain.UserID(m.ReceiverID),
		Content:    m.Content,
		IsRead:     m.IsRead,
		CreatedAt:  m.CreatedAt,
	}
}
