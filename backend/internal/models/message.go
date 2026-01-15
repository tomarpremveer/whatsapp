package models

import "time"

type Message struct {
	MessageID       string    `json:"messageId"`
	ClientMessageID string    `json:"clientMessageId"`
	ConversationID  string    `json:"conversationId"`
	SenderID        string    `json:"senderId"`
	ReceiverID      string    `json:"receiverId"`
	Content         string    `json:"content"`
	CreatedAt       time.Time `json:"createdAt"`
}

type SendMessageInput struct {
	ClientMessageID string `json:"clientMessageId"`
	ConversationID  string `json:"conversationId"`
	SenderID        string `json:"senderId"`
	ReceiverID      string `json:"receiverId"`
	Content         string `json:"content"`
}

type SendMessageResult struct {
	MessageId       string    `json:"messageId"`
	ClientMessageID string    `json:"clientMessageId"`
	CreatedAt       time.Time `json:"createdAt"`
}
