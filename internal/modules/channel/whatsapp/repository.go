package whatsapp

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/botdefaults"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type WhatsAppAccount struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenantId"`
	UserID            string    `json:"userId"`
	Name              string    `json:"name"`
	PhoneNumberID     string    `json:"phoneNumberId"`
	BusinessAccountID string    `json:"businessAccountId"`
	AccessToken       string    `json:"-"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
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

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(account *WhatsAppAccount) error {
	query := `
		INSERT INTO whatsapp_accounts (id, tenant_id, user_id, name, phone_number_id, business_account_id, access_token, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.DB.Exec(query,
		account.ID,
		account.TenantID,
		account.UserID,
		account.Name,
		account.PhoneNumberID,
		account.BusinessAccountID,
		account.AccessToken,
		account.Status,
		account.CreatedAt,
		account.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByTenantID(tenantID string) ([]*WhatsAppAccount, error) {
	return r.ListByUserID(tenantID)
}

func (r *Repository) ListByUserID(userID string) ([]*WhatsAppAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, phone_number_id, business_account_id, status, created_at, updated_at
		FROM whatsapp_accounts
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*WhatsAppAccount
	for rows.Next() {
		var a WhatsAppAccount
		err := rows.Scan(
			&a.ID,
			&a.TenantID,
			&a.UserID,
			&a.Name,
			&a.PhoneNumberID,
			&a.BusinessAccountID,
			&a.Status,
			&a.CreatedAt,
			&a.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, &a)
	}
	return accounts, nil
}

func (r *Repository) GetByID(id string) (*WhatsAppAccount, error) {
	query := `
		SELECT id, tenant_id, name, phone_number_id, business_account_id, status, created_at, updated_at
		FROM whatsapp_accounts
		WHERE id = $1
	`
	var a WhatsAppAccount
	err := r.db.DB.QueryRow(query, id).Scan(
		&a.ID,
		&a.TenantID,
		&a.Name,
		&a.PhoneNumberID,
		&a.BusinessAccountID,
		&a.Status,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) GetByIDWithSecret(id string) (*WhatsAppAccount, error) {
	query := `
		SELECT id, tenant_id, name, phone_number_id, business_account_id, access_token, status, created_at, updated_at
		FROM whatsapp_accounts
		WHERE id = $1
	`
	var a WhatsAppAccount
	err := r.db.DB.QueryRow(query, id).Scan(
		&a.ID,
		&a.TenantID,
		&a.Name,
		&a.PhoneNumberID,
		&a.BusinessAccountID,
		&a.AccessToken,
		&a.Status,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) GetByPhoneNumberID(phoneNumberID string) (*WhatsAppAccount, error) {
	query := `
		SELECT id, tenant_id, name, phone_number_id, business_account_id, access_token, status, created_at, updated_at
		FROM whatsapp_accounts
		WHERE phone_number_id = $1
	`
	var a WhatsAppAccount
	err := r.db.DB.QueryRow(query, phoneNumberID).Scan(
		&a.ID,
		&a.TenantID,
		&a.Name,
		&a.PhoneNumberID,
		&a.BusinessAccountID,
		&a.AccessToken,
		&a.Status,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM whatsapp_accounts WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

func (r *Repository) Update(account *WhatsAppAccount) error {
	query := `
		UPDATE whatsapp_accounts
		SET name = $2, phone_number_id = $3, business_account_id = $4, access_token = $5, status = $6, updated_at = $7
		WHERE id = $1
	`
	_, err := r.db.DB.Exec(query,
		account.ID,
		account.Name,
		account.PhoneNumberID,
		account.BusinessAccountID,
		account.AccessToken,
		account.Status,
		account.UpdatedAt,
	)
	return err
}

func (r *Repository) CreateMessage(msg *Message) error {
	query := `
		INSERT INTO messages (id, conversation_id, content, sender, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.DB.Exec(query,
		msg.ID,
		msg.ConversationID,
		msg.Content,
		msg.Sender,
		msg.Status,
		msg.CreatedAt,
	)
	return err
}

func (r *Repository) CreateMessageWithImage(msg *Message) error {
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

func (r *Repository) GetOrCreateConversation(tenantID, customerID, customerName, customerPhone, whatsappAccountID string) (string, error) {
	var conversationID string
	query := `SELECT id FROM conversations WHERE customer_id = $1 AND whatsapp_account_id = $2`
	err := r.db.DB.QueryRow(query, customerID, whatsappAccountID).Scan(&conversationID)
	if err == nil {
		return conversationID, nil
	}

	if err != sql.ErrNoRows {
		return "", err
	}

	// Create new conversation
	conversationID = generateUUID()
	botEnabled, aiEnabled := botdefaults.Lookup(r.db, tenantID, "whatsapp", whatsappAccountID)
	insertQuery := `
		INSERT INTO conversations (id, tenant_id, customer_id, customer_name, whatsapp_account_id, status, bot_enabled, ai_auto_reply_enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'open', $6, $7, NOW(), NOW())
	`
	_, err = r.db.DB.Exec(insertQuery, conversationID, tenantID, customerID, customerName, whatsappAccountID, botEnabled, aiEnabled)
	if err != nil {
		return "", err
	}

	return conversationID, nil
}

func (r *Repository) UpdateConversationLastMessage(conversationID, content string) error {
	query := `
		UPDATE conversations
		SET last_message = $2, last_message_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.DB.Exec(query, conversationID, content)
	return err
}

func (r *Repository) GetConversationByID(conversationID string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, customer_id, COALESCE(customer_name, ''), COALESCE(whatsapp_account_id::text, ''), COALESCE(waha_account_id::text, '')
		FROM conversations
		WHERE id = $1
	`
	var c Conversation
	err := r.db.DB.QueryRow(query, conversationID).Scan(
		&c.ID,
		&c.TenantID,
		&c.CustomerID,
		&c.CustomerName,
		&c.WhatsAppAccountID,
		&c.WAHAAccountID,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

type Conversation struct {
	ID                string
	TenantID          string
	CustomerID        string
	CustomerName      string
	WhatsAppAccountID string
	WAHAAccountID     string
}

func generateUUID() string {
	return uuid.New().String()
}
