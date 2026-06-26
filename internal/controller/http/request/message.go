package request

import (
	"blok/internal/domain"

	"github.com/google/uuid"
)

type SendMessage struct {
	ReceiverID uuid.UUID `json:"receiver_id"`
	Content    string    `json:"content"`
}

func (s SendMessage) ToDomain() domain.Message {
	return domain.Message{
		ReceiverID: domain.UserID(s.ReceiverID),
		Content:    s.Content,
	}
}
