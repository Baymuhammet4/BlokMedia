package postgres_interface

import (
	"blok/internal/domain"
	"context"

	"github.com/google/uuid"
)

type MessageRepository interface {
	Create(ctx context.Context, message domain.Message) error
	GetConversation(ctx context.Context, senderID, receiverID uuid.UUID) ([]domain.Message, error)
	GetUsers(ctx context.Context) ([]domain.User, error)
}
