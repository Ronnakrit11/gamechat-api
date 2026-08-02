package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

const (
	// Queue names
	IncomingMessageQueue = "queue:incoming_messages"
	OutgoingMessageQueue = "queue:outgoing_messages"

	// Dead letter queues — messages that failed processing
	DLQIncoming = "queue:dlq:incoming"
	DLQOutgoing = "queue:dlq:outgoing"

	// Rate limiting keys
	RateLimitKeyPrefix = "ratelimit:line:"
)

// IncomingMessage represents a message received from LINE or WhatsApp
type IncomingMessage struct {
	LineAccountID     string    `json:"line_account_id,omitempty"`
	WhatsAppAccountID string    `json:"whatsapp_account_id,omitempty"`
	LineUserID        string    `json:"line_user_id,omitempty"`
	WhatsAppUserID    string    `json:"whatsapp_user_id,omitempty"`
	MessageID         string    `json:"message_id"`
	MessageType       string    `json:"message_type"`
	Content           string    `json:"content"`
	ImageURL          string    `json:"image_url,omitempty"`
	StickerURL        string    `json:"sticker_url,omitempty"`
	ReplyToken        string    `json:"reply_token,omitempty"`
	Timestamp         time.Time `json:"timestamp"`
	Platform          string    `json:"platform"`
	IsGroup           bool      `json:"is_group,omitempty"`
	GroupID           string    `json:"group_id,omitempty"`
	SenderName        string    `json:"sender_name,omitempty"`
	SenderAvatar      string    `json:"sender_avatar,omitempty"`
}

// OutgoingMessage represents a message to be sent to LINE
type OutgoingMessage struct {
	LineAccountID  string `json:"line_account_id"`
	ConversationID string `json:"conversation_id"`
	LineUserID     string `json:"line_user_id"`
	Content        string `json:"content"`
	ReplyToken     string `json:"reply_token,omitempty"`
	MessageID      string `json:"message_id"`
}

// MessageQueue handles message queuing operations
type MessageQueue struct {
	redis *RedisClient
}

// NewMessageQueue creates a new message queue
func NewMessageQueue(redis *RedisClient) *MessageQueue {
	return &MessageQueue{redis: redis}
}

// PushIncoming adds an incoming message to the queue
func (q *MessageQueue) PushIncoming(ctx context.Context, msg *IncomingMessage) error {
	return q.redis.Push(ctx, IncomingMessageQueue, msg)
}

// PopIncoming retrieves an incoming message from the queue
func (q *MessageQueue) PopIncoming(ctx context.Context, timeout time.Duration) (*IncomingMessage, error) {
	data, err := q.redis.Pop(ctx, IncomingMessageQueue, timeout)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}

	var msg IncomingMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// PushOutgoing adds an outgoing message to the queue
func (q *MessageQueue) PushOutgoing(ctx context.Context, msg *OutgoingMessage) error {
	return q.redis.Push(ctx, OutgoingMessageQueue, msg)
}

// PopOutgoing retrieves an outgoing message from the queue
func (q *MessageQueue) PopOutgoing(ctx context.Context, timeout time.Duration) (*OutgoingMessage, error) {
	data, err := q.redis.Pop(ctx, OutgoingMessageQueue, timeout)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}

	var msg OutgoingMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// CheckRateLimit checks if we can send a message (LINE API rate limit: 100,000/min)
// Returns true if allowed, false if rate limited
func (q *MessageQueue) CheckRateLimit(ctx context.Context, lineAccountID string) (bool, error) {
	key := RateLimitKeyPrefix + lineAccountID
	
	count, err := q.redis.Incr(ctx, key)
	if err != nil {
		return false, err
	}

	// Set expiration on first increment
	if count == 1 {
		if err := q.redis.Expire(ctx, key, time.Minute); err != nil {
			log.Printf("Failed to set expiration on rate limit key: %v", err)
		}
	}

	// LINE API limit is 100,000 per minute, we use 90,000 to be safe
	return count <= 90000, nil
}

// DLQMessage wraps a failed message with error context for inspection.
type DLQMessage struct {
	MessageID  string    `json:"message_id"`
	Platform   string    `json:"platform"`
	Error      string    `json:"error"`
	FailedAt   time.Time `json:"failed_at"`
	RawPayload []byte    `json:"raw_payload"`
}

// PushIncomingToDLQ sends a failed incoming message to the dead letter queue.
func (q *MessageQueue) PushIncomingToDLQ(ctx context.Context, msg *IncomingMessage, reason string) error {
	raw, _ := json.Marshal(msg)
	dlq := &DLQMessage{
		MessageID:  msg.MessageID,
		Platform:   msg.Platform,
		Error:      reason,
		FailedAt:   time.Now(),
		RawPayload: raw,
	}
	if err := q.redis.Push(ctx, DLQIncoming, dlq); err != nil {
		return fmt.Errorf("push to DLQ incoming: %w", err)
	}
	return nil
}

// PushOutgoingToDLQ sends a failed outgoing message to the dead letter queue.
func (q *MessageQueue) PushOutgoingToDLQ(ctx context.Context, msg *OutgoingMessage, reason string) error {
	raw, _ := json.Marshal(msg)
	dlq := &DLQMessage{
		MessageID:  msg.MessageID,
		Platform:   "line",
		Error:      reason,
		FailedAt:   time.Now(),
		RawPayload: raw,
	}
	if err := q.redis.Push(ctx, DLQOutgoing, dlq); err != nil {
		return fmt.Errorf("push to DLQ outgoing: %w", err)
	}
	return nil
}

// GetQueueLength returns the number of messages in a queue
func (q *MessageQueue) GetQueueLength(ctx context.Context, queueName string) (int64, error) {
	return q.redis.Len(ctx, queueName)
}
