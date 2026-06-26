package service

import (
	"blok/internal/database"
	"blok/internal/domain"
	"blok/pkg/ws"
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

type messageUseCase struct {
	psqlStore database.PSQLDBStore
	wsManager *ws.Manager
}

func NewMessageUseCase(psqlStore database.PSQLDBStore, wsManager *ws.Manager) *messageUseCase {
	return &messageUseCase{psqlStore: psqlStore, wsManager: wsManager}
}

func (s *messageUseCase) SendMessage(ctx context.Context, message domain.Message) error {
	if err := s.psqlStore.MessageRepo().Create(ctx, message); err != nil {
		return err
	}
	data, _ := json.Marshal(map[string]interface{}{
		"sender_id": uuid.UUID(message.SenderID).String(),
		"content":   message.Content,
	})
	s.wsManager.Send(uuid.UUID(message.ReceiverID).String(), data)
	return nil
}

func (s *messageUseCase) GetConversation(ctx context.Context, senderID, receiverID uuid.UUID) ([]domain.Message, error) {
	return s.psqlStore.MessageRepo().GetConversation(ctx, senderID, receiverID)
}

func (s *messageUseCase) GetUsers(ctx context.Context) ([]domain.User, error) {
	return s.psqlStore.MessageRepo().GetUsers(ctx)
}
