package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/premveer/whatsapp-mini/internal/models"
	"github.com/premveer/whatsapp-mini/internal/repository"
)

// Ensure SQLMessageStore implements repository.MessageRepository
var _ repository.MessageRepository = &SQLMessageStore{}

type SQLMessageStore struct {
	db *pgxpool.Pool
}

func NewSQLMessageStore(db *pgxpool.Pool) *SQLMessageStore {
	return &SQLMessageStore{db: db}
}

func (s *SQLMessageStore) Save(ctx context.Context, message models.Message) error {
	query := `
		INSERT INTO messages (
			message_id, client_message_id, conversation_id, 
			sender_id, receiver_id, content, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := s.db.Exec(ctx, query,
		message.MessageID,
		message.ClientMessageID,
		message.ConversationID,
		message.SenderID,
		message.ReceiverID,
		message.Content,
		message.CreatedAt.Unix(),
	)
	if err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}
	return nil
}

func (s *SQLMessageStore) FindByClientMessageId(
	ctx context.Context,
	senderId string,
	clientMessageId string,
) (*models.Message, error) {

	query := `SELECT message_id, client_message_id, conversation_id,
				sender_id, receiver_id, content, created_at
			FROM messages
			WHERE sender_id = $1 AND client_message_id = $2
	`
	var msg models.Message
	var createdAt int64
	err := s.db.QueryRow(ctx, query, senderId, clientMessageId).Scan(
		&msg.MessageID,
		&msg.ClientMessageID,
		&msg.ConversationID,
		&msg.SenderID,
		&msg.ReceiverID,
		&msg.Content,
		&createdAt,
	)

	msg.CreatedAt = time.Unix(createdAt, 0)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // Or return a specific ErrNotFound
		}
		return nil, fmt.Errorf("failed to find message: %w", err)
	}
	return &msg, nil
}

func (s *SQLMessageStore) ListByConversation(
	ctx context.Context,
	conversationID string,
	limit int,
	before time.Time,
) ([]models.Message, error) {
	query := `
		SELECT
			message_id, client_message_id, conversation_id,
			sender_id, receiver_id, content, created_at
		FROM messages
		WHERE conversation_id = $1 AND created_at < $2
		ORDER BY created_at DESC
		LIMIT $3
	`

	rows, err := s.db.Query(ctx, query, conversationID, before.Unix(), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list messages: %w", err)
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		var createdAt int64
		err := rows.Scan(
			&msg.MessageID,
			&msg.ClientMessageID,
			&msg.ConversationID,
			&msg.SenderID,
			&msg.ReceiverID,
			&msg.Content,
			&createdAt,
		)
		msg.CreatedAt = time.Unix(createdAt, 0)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iteration error: %w", err)
	}

	return messages, nil
}
