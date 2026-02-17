package wasender

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

type WaSenderAccount struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenantId"`
	Name          string    `json:"name"`
	APIKey        string    `json:"-"`
	WebhookSecret string    `json:"-"`
	SessionID     string    `json:"sessionId,omitempty"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	Content        string    `json:"content"`
	ImageURL       string    `json:"imageUrl,omitempty"`
	Sender         string    `json:"sender"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"createdAt"`
}

type Conversation struct {
	ID                string
	TenantID          string
	CustomerID        string
	CustomerName      string
	CustomerPhone     string
	WaSenderAccountID string
	Platform          string
	Status            string
}

func (r *Repository) Create(account *WaSenderAccount) error {
	query := `
		INSERT INTO wasender_accounts (id, tenant_id, name, api_key, webhook_secret, session_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query,
		account.ID,
		account.TenantID,
		account.Name,
		account.APIKey,
		account.WebhookSecret,
		account.SessionID,
		account.Status,
		account.CreatedAt,
		account.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*WaSenderAccount, error) {
	query := `
		SELECT id, tenant_id, name, session_id, status, created_at, updated_at
		FROM wasender_accounts
		WHERE id = $1
	`
	var account WaSenderAccount
	var sessionID sql.NullString
	err := r.db.DB.QueryRow(query, id).Scan(
		&account.ID,
		&account.TenantID,
		&account.Name,
		&sessionID,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if sessionID.Valid {
		account.SessionID = sessionID.String
	}
	return &account, nil
}

func (r *Repository) GetByIDWithSecret(id string) (*WaSenderAccount, error) {
	query := `
		SELECT id, tenant_id, name, api_key, webhook_secret, session_id, status, created_at, updated_at
		FROM wasender_accounts
		WHERE id = $1
	`
	var account WaSenderAccount
	var webhookSecret sql.NullString
	var sessionID sql.NullString
	err := r.db.DB.QueryRow(query, id).Scan(
		&account.ID,
		&account.TenantID,
		&account.Name,
		&account.APIKey,
		&webhookSecret,
		&sessionID,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if webhookSecret.Valid {
		account.WebhookSecret = webhookSecret.String
	}
	if sessionID.Valid {
		account.SessionID = sessionID.String
	}
	return &account, nil
}

func (r *Repository) List(tenantID string) ([]*WaSenderAccount, error) {
	query := `
		SELECT id, tenant_id, name, session_id, status, created_at, updated_at
		FROM wasender_accounts
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*WaSenderAccount
	for rows.Next() {
		var account WaSenderAccount
		var sessionID sql.NullString
		err := rows.Scan(
			&account.ID,
			&account.TenantID,
			&account.Name,
			&sessionID,
			&account.Status,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if sessionID.Valid {
			account.SessionID = sessionID.String
		}
		accounts = append(accounts, &account)
	}
	return accounts, nil
}

func (r *Repository) Update(account *WaSenderAccount) error {
	query := `
		UPDATE wasender_accounts
		SET name = $2, api_key = $3, webhook_secret = $4, session_id = $5, status = $6, updated_at = $7
		WHERE id = $1
	`
	_, err := r.db.DB.Exec(query,
		account.ID,
		account.Name,
		account.APIKey,
		account.WebhookSecret,
		account.SessionID,
		account.Status,
		account.UpdatedAt,
	)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM wasender_accounts WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

func (r *Repository) GetOrCreateConversation(tenantID, customerID, customerName, customerPhone, accountID string) (string, error) {
	// Try to find existing conversation
	var conversationID string
	query := `
		SELECT id FROM conversations
		WHERE tenant_id = $1 AND customer_id = $2 AND wasender_account_id = $3
	`
	err := r.db.DB.QueryRow(query, tenantID, customerID, accountID).Scan(&conversationID)
	if err == nil {
		return conversationID, nil
	}

	// Create new conversation
	conversationID = generateUUID()
	insertQuery := `
		INSERT INTO conversations (id, tenant_id, customer_id, customer_name, customer_phone, wasender_account_id, platform, status, unread_count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'wasender', 'open', 1, NOW(), NOW())
	`
	_, err = r.db.DB.Exec(insertQuery,
		conversationID,
		tenantID,
		customerID,
		customerName,
		customerPhone,
		accountID,
	)
	if err != nil {
		return "", err
	}
	return conversationID, nil
}

func (r *Repository) CreateMessage(msg *Message) error {
	query := `
		INSERT INTO messages (id, conversation_id, content, image_url, sender, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.DB.Exec(query,
		msg.ID,
		msg.ConversationID,
		msg.Content,
		msg.ImageURL,
		msg.Sender,
		msg.Status,
		msg.CreatedAt,
	)
	return err
}

func (r *Repository) UpdateConversationLastMessage(conversationID, lastMessage string) error {
	query := `
		UPDATE conversations
		SET last_message = $2, last_message_at = NOW(), unread_count = unread_count + 1, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.DB.Exec(query, conversationID, lastMessage)
	return err
}

func generateUUID() string {
	return uuid.New().String()
}

func (r *Repository) GetConversationByID(id string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, customer_id, customer_name, customer_phone, wasender_account_id, platform, status
		FROM conversations
		WHERE id = $1
	`
	var conv Conversation
	var wasenderAccountID sql.NullString
	err := r.db.DB.QueryRow(query, id).Scan(
		&conv.ID,
		&conv.TenantID,
		&conv.CustomerID,
		&conv.CustomerName,
		&conv.CustomerPhone,
		&wasenderAccountID,
		&conv.Platform,
		&conv.Status,
	)
	if err != nil {
		return nil, err
	}
	if wasenderAccountID.Valid {
		conv.WaSenderAccountID = wasenderAccountID.String
	}
	return &conv, nil
}
