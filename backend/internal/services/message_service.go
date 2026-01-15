package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/premveer/whatsapp-mini/internal/models"
	"github.com/premveer/whatsapp-mini/internal/repository"
)

type MessageService struct {
	repo repository.MessageRepository
}

var ErrInvalidInput = errors.New("invalid send message input")
var ErrNoConversationID = errors.New("No conversation id provided")

func validateSendMessageInput(in models.SendMessageInput) error {
	if in.ClientMessageID == "" ||
		in.ConversationID == "" ||
		in.SenderID == "" ||
		in.ReceiverID == "" ||
		in.Content == "" {
		return ErrInvalidInput
	}
	return nil
}

func NewSQLMessageService(repo repository.MessageRepository) *MessageService {
	return &MessageService{
		repo: repo,
	}
}

func (msgService *MessageService) SendMessage(ctx context.Context, in models.SendMessageInput) (*models.SendMessageResult, error) {
	if err := validateSendMessageInput(in); err != nil {
		return nil, err
	}

	existing, err := msgService.repo.FindByClientMessageId(ctx, in.SenderID, in.ClientMessageID)

	if err != nil {
		return &models.SendMessageResult{}, err
	}

	if existing != nil {
		return &models.SendMessageResult{
			MessageId:       existing.MessageID,
			ClientMessageID: existing.ClientMessageID,
			CreatedAt:       existing.CreatedAt,
		}, nil
	}

	now := time.Now().UTC()
	messageId := uuid.NewString()

	msg := models.Message{
		MessageID:       messageId,
		ClientMessageID: in.ClientMessageID,
		ConversationID:  in.ConversationID,
		SenderID:        in.SenderID,
		ReceiverID:      in.ReceiverID,
		Content:         in.Content,
		CreatedAt:       now,
	}

	if err := msgService.repo.Save(ctx, msg); err != nil {
		return nil, err
	}

	return &models.SendMessageResult{
		MessageId:       messageId,
		ClientMessageID: in.ClientMessageID,
		CreatedAt:       now,
	}, nil
}

func (msgService *MessageService) GetConversationMessages(ctx context.Context, conversationID string, limit int, before time.Time) ([]models.Message, error) {
	if conversationID == "" {
		return nil, ErrNoConversationID
	}

	if limit <= 0 {
		limit = 10
	}

	if before.IsZero() {
		before = time.Now().UTC()
	}

	messages, err := msgService.repo.ListByConversation(ctx, conversationID, limit, before)

	if err != nil {
		return nil, err
	}

	return messages, nil
}
