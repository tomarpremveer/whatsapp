package models

import "time"

type Message struct {
	MessageID       string
	ClientMessageID string
	ConversationID  string
	SenderID        string
	ReceiverID      string
	Content         string
	CreatedAt       time.Time
}
