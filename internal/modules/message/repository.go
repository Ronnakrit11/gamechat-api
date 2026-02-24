package message

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	Content        string    `json:"content"`
	ImageURL       string    `json:"imageUrl,omitempty"`
	StickerURL     string    `json:"stickerUrl,omitempty"`
	Sender         string    `json:"sender"`
	SenderName     string    `json:"senderName,omitempty"`
	SenderAvatar   string    `json:"senderAvatar,omitempty"`
	Status         string    `json:"status"`
	Timestamp      time.Time `json:"timestamp"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// DB exposes the underlying database connection for direct queries
func (r *Repository) DB() *storage.Postgres {
	return r.db
}

func (r *Repository) List(tenantID, conversationID string) ([]*Message, error) {
	query := `
		SELECT m.id, m.conversation_id, m.content, COALESCE(m.image_url, ''), COALESCE(m.sticker_url, ''), m.sender, COALESCE(m.sender_name, ''), COALESCE(m.sender_avatar, ''), m.status, m.created_at
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		WHERE m.conversation_id = $1 AND c.tenant_id = $2
		ORDER BY m.created_at ASC
		LIMIT 1000
	`

	rows, err := r.db.DB.Query(query, conversationID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*Message
	for rows.Next() {
		msg := &Message{}
		if err := rows.Scan(
			&msg.ID, &msg.ConversationID, &msg.Content, &msg.ImageURL, &msg.StickerURL, &msg.Sender, &msg.SenderName, &msg.SenderAvatar, &msg.Status, &msg.Timestamp,
		); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

func (r *Repository) ListByConversationID(conversationID string, limit, offset int) ([]*Message, error) {
	query := `
		SELECT id, conversation_id, content, COALESCE(image_url, ''), COALESCE(sticker_url, ''), sender, COALESCE(sender_name, ''), COALESCE(sender_avatar, ''), status, created_at
		FROM messages
		WHERE conversation_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.DB.Query(query, conversationID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*Message
	for rows.Next() {
		msg := &Message{}
		if err := rows.Scan(
			&msg.ID, &msg.ConversationID, &msg.Content, &msg.ImageURL, &msg.StickerURL, &msg.Sender, &msg.SenderName, &msg.SenderAvatar, &msg.Status, &msg.Timestamp,
		); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

func (r *Repository) Create(msg *Message) error {
	query := `
		INSERT INTO messages (id, conversation_id, content, image_url, sender, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.DB.Exec(query,
		msg.ID, msg.ConversationID, msg.Content, msg.ImageURL, msg.Sender, msg.Status, msg.Timestamp,
	)
	return err
}

func (r *Repository) CreateWithSenderName(msg *Message) error {
	query := `
		INSERT INTO messages (id, conversation_id, content, image_url, sender, sender_name, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.DB.Exec(query,
		msg.ID, msg.ConversationID, msg.Content, msg.ImageURL, msg.Sender, msg.SenderName, msg.Status, msg.Timestamp,
	)
	return err
}

func (r *Repository) UpdateSenderName(messageID, senderName string) error {
	query := `UPDATE messages SET sender_name = $1 WHERE id = $2`
	_, err := r.db.DB.Exec(query, senderName, messageID)
	return err
}

func (r *Repository) CreateBotMessage(id, conversationID, content string, createdAt time.Time) (*Message, error) {
	query := `INSERT INTO messages (id, conversation_id, content, sender, status, created_at) VALUES ($1, $2, $3, 'agent', 'sent', $4)`
	_, err := r.db.DB.Exec(query, id, conversationID, content, createdAt)
	if err != nil {
		return nil, err
	}
	return &Message{
		ID:             id,
		ConversationID: conversationID,
		Content:        content,
		Sender:         "agent",
		Status:         "sent",
		Timestamp:      createdAt,
	}, nil
}

func (r *Repository) CreateBotImageMessage(id, conversationID, content, imageURL string, createdAt time.Time) (*Message, error) {
	query := `INSERT INTO messages (id, conversation_id, content, image_url, sender, status, created_at) VALUES ($1, $2, $3, $4, 'agent', 'sent', $5)`
	_, err := r.db.DB.Exec(query, id, conversationID, content, imageURL, createdAt)
	if err != nil {
		return nil, err
	}
	return &Message{
		ID:             id,
		ConversationID: conversationID,
		Content:        content,
		ImageURL:       imageURL,
		Sender:         "agent",
		Status:         "sent",
		Timestamp:      createdAt,
	}, nil
}
