package models

import "time"

type Message struct {
	MessageId       string
	ClientMessageId string
	ConversationId  string
	SenderId        string
	ReceiverId      string
	Content         string
	CreatedAt       time.Time
}
