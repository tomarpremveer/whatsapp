CREATE TABLE messages (
    message_id TEXT PRIMARY KEY,
    client_message_id TEXT NOT NULL,
    conversation_id TEXT NOT NULL,
    sender_id TEXT NOT NULL,
    receiver_id TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE UNIQUE INDEX idx_messages_idempotency
ON messages(sender_id, client_message_id);

CREATE INDEX idx_messages_conversation_time
ON messages(conversation_id, created_at);