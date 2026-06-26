package postgres

import (
	"blok/internal/domain"
	"blok/internal/models"
	"blok/pkg/connection"
	"context"

	"github.com/google/uuid"
)

type messageRepository struct {
	psqlDB connection.DB
}

func NewMessageRepository(psqlDB connection.DB) *messageRepository {
	return &messageRepository{psqlDB: psqlDB}
}

func (r *messageRepository) Create(ctx context.Context, message domain.Message) error {
	query := `INSERT INTO messages (sender_id, receiver_id, content) VALUES($1, $2, $3)`
	_, err := r.psqlDB.Exec(ctx, query,
		uuid.UUID(message.SenderID),
		uuid.UUID(message.ReceiverID),
		message.Content)
	return err
}

func (r *messageRepository) GetConversation(ctx context.Context, senderID, receiverID uuid.UUID) ([]domain.Message, error) {
	var m []models.Message
	err := r.psqlDB.Select(ctx, &m,
		`SELECT message_id, sender_id, receiver_id, content, is_read, created_at
         FROM messages
         WHERE (sender_id=$1 AND receiver_id=$2) OR (sender_id=$2 AND receiver_id=$1)
         ORDER BY created_at ASC`,
		senderID, receiverID)
	if err != nil {
		return nil, err
	}
	messages := make([]domain.Message, len(m))
	for i, msg := range m {
		messages[i] = msg.ToDomain()
	}
	return messages, nil
}

func (r *messageRepository) GetUsers(ctx context.Context) ([]domain.User, error) {
	var m []models.User
	err := r.psqlDB.Select(ctx, &m,
		`SELECT user_id, username, user_photo FROM users`)
	if err != nil {
		return nil, err
	}
	users := make([]domain.User, len(m))
	for i, u := range m {
		users[i] = u.ToDomain()
	}
	return users, nil
}
