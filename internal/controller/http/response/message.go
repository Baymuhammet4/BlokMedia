package response

import (
	"blok/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Message struct {
	MessageID  int       `json:"message_id"`
	SenderID   uuid.UUID `json:"sender_id"`
	ReceiverID uuid.UUID `json:"receiver_id"`
	Content    string    `json:"content"`
	IsRead     bool      `json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`
}

func MessageFromDomain(m domain.Message) Message {
	return Message{
		MessageID:  m.MessageID,
		SenderID:   uuid.UUID(m.SenderID),
		ReceiverID: uuid.UUID(m.ReceiverID),
		Content:    m.Content,
		IsRead:     m.IsRead,
		CreatedAt:  m.CreatedAt,
	}
}

type UserList struct {
	UserID    uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	UserPhoto string    `json:"user_photo"`
}

func UserListFromDomain(u domain.User) UserList {
	return UserList{
		UserID:    uuid.UUID(u.UserID),
		Username:  u.Username,
		UserPhoto: u.UserPhoto,
	}
}
