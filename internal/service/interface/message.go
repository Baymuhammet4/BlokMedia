package service_interface

import (
	"blok/internal/domain"
	"context"

	"github.com/google/uuid"
)

type MessageService interface {
	SendMessage(ctx context.Context, message domain.Message) error
	GetConversation(ctx context.Context, senderID, receiverID uuid.UUID) ([]domain.Message, error)
	GetUsers(ctx context.Context) ([]domain.User, error)
}
