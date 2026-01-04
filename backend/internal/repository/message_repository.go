package repository

import (
	"context"
	"time"

	"github.com/premveer/whatsapp-mini/internal/models"
)

type MessageRepository interface {
	Save(ctx context.Context, message models.Message) error

	FindByClientMessageId(
		ctx context.Context,
		senderId string,
		clientMessageId string,
	) (*models.Message, error)

	ListByConversation(
		ctx context.Context,
		conversationID string,
		limit int,
		before time.Time,
	) ([]models.Message, error)
}
