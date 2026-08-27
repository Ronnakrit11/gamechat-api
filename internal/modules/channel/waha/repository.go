package waha

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/modules/botdefaults"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type WAHAAccount struct {
	ID          string    `json:"id" db:"id"`
	TenantID    string    `json:"tenantId" db:"tenant_id"`
	UserID      string    `json:"userId" db:"user_id"`
	Name        string    `json:"name" db:"name"`
	SessionName string    `json:"sessionName" db:"session_name"`
	PhoneNumber string    `json:"phoneNumber" db:"phone_number"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

type Conversation struct {
	ID             string     `json:"id" db:"id"`
	TenantID       string     `json:"tenantId" db:"tenant_id"`
	WAHAAccountID  string     `json:"wahaAccountId" db:"waha_account_id"`
	CustomerID     string     `json:"customerId" db:"customer_id"`
	CustomerName   string     `json:"customerName" db:"customer_name"`
	CustomerAvatar string     `json:"customerAvatar" db:"customer_avatar"`
	Platform       string     `json:"platform" db:"platform"`
	Status         string     `json:"status" db:"status"`
	LastMessage    string     `json:"lastMessage" db:"last_message"`
	LastMessageAt  *time.Time `json:"lastMessageAt" db:"last_message_at"`
	CreatedAt      time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt      time.Time  `json:"updatedAt" db:"updated_at"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(account *WAHAAccount) error {
	query := `
		INSERT INTO waha_accounts (id, tenant_id, user_id, name, session_name, phone_number, status, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	return r.db.DB.QueryRow(query,
		account.TenantID,
		account.UserID,
		account.Name,
		account.SessionName,
		account.PhoneNumber,
		account.Status,
	).Scan(&account.ID, &account.CreatedAt, &account.UpdatedAt)
}

func (r *Repository) List(tenantID string) ([]*WAHAAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, session_name, phone_number, status, created_at, updated_at
		FROM waha_accounts
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*WAHAAccount
	for rows.Next() {
		account := &WAHAAccount{}
		err := rows.Scan(
			&account.ID,
			&account.TenantID,
			&account.UserID,
			&account.Name,
			&account.SessionName,
			&account.PhoneNumber,
			&account.Status,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

func (r *Repository) GetByID(id string) (*WAHAAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, session_name, phone_number, status, created_at, updated_at
		FROM waha_accounts
		WHERE id = $1
	`
	account := &WAHAAccount{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&account.ID,
		&account.TenantID,
		&account.UserID,
		&account.Name,
		&account.SessionName,
		&account.PhoneNumber,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *Repository) GetBySessionName(sessionName string) (*WAHAAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, session_name, phone_number, status, created_at, updated_at
		FROM waha_accounts
		WHERE session_name = $1
	`
	account := &WAHAAccount{}
	err := r.db.DB.QueryRow(query, sessionName).Scan(
		&account.ID,
		&account.TenantID,
		&account.UserID,
		&account.Name,
		&account.SessionName,
		&account.PhoneNumber,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *Repository) Update(account *WAHAAccount) error {
	query := `
		UPDATE waha_accounts
		SET name = $1, phone_number = $2, status = $3, updated_at = NOW()
		WHERE id = $4
	`
	_, err := r.db.DB.Exec(query, account.Name, account.PhoneNumber, account.Status, account.ID)
	return err
}

func (r *Repository) UpdateStatus(id, status string) error {
	query := `UPDATE waha_accounts SET status = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.DB.Exec(query, status, id)
	return err
}

func (r *Repository) UpdatePhoneNumber(id, phoneNumber string) error {
	query := `UPDATE waha_accounts SET phone_number = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.DB.Exec(query, phoneNumber, id)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM waha_accounts WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

func (r *Repository) GetOrCreateConversation(wahaAccountID, customerID, customerName, tenantID string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, waha_account_id, customer_id, customer_name, COALESCE(customer_avatar, ''), platform, status, last_message, last_message_at, created_at, updated_at
		FROM conversations
		WHERE waha_account_id = $1 AND customer_id = $2
	`

	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, wahaAccountID, customerID).Scan(
		&conv.ID,
		&conv.TenantID,
		&conv.WAHAAccountID,
		&conv.CustomerID,
		&conv.CustomerName,
		&conv.CustomerAvatar,
		&conv.Platform,
		&conv.Status,
		&conv.LastMessage,
		&conv.LastMessageAt,
		&conv.CreatedAt,
		&conv.UpdatedAt,
	)

	if err != nil {
		botEnabled, aiEnabled := botdefaults.Lookup(r.db, tenantID, "whatsapp", wahaAccountID)

		insertQuery := `
			INSERT INTO conversations (id, tenant_id, waha_account_id, customer_id, customer_name, platform, status, last_message, last_message_at, bot_enabled, ai_auto_reply_enabled)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, 'whatsapp', 'open', '', NOW(), $5, $6)
			RETURNING id, tenant_id, waha_account_id, customer_id, customer_name, platform, status, last_message, last_message_at, created_at, updated_at
		`

		err = r.db.DB.QueryRow(insertQuery, tenantID, wahaAccountID, customerID, customerName, botEnabled, aiEnabled).Scan(
			&conv.ID,
			&conv.TenantID,
			&conv.WAHAAccountID,
			&conv.CustomerID,
			&conv.CustomerName,
			&conv.Platform,
			&conv.Status,
			&conv.LastMessage,
			&conv.LastMessageAt,
			&conv.CreatedAt,
			&conv.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
	} else if customerName != customerID && conv.CustomerName != customerName {
		updateQuery := `UPDATE conversations SET customer_name = $1, updated_at = NOW() WHERE id = $2`
		r.db.DB.Exec(updateQuery, customerName, conv.ID)
		conv.CustomerName = customerName
	}

	return conv, nil
}

func (r *Repository) UpdateConversationLastMessage(convID, lastMessage string) error {
	query := `UPDATE conversations SET last_message = $1, last_message_at = NOW(), updated_at = NOW() WHERE id = $2`
	_, err := r.db.DB.Exec(query, lastMessage, convID)
	return err
}

func (r *Repository) UpdateConversationAvatar(convID, avatarURL string) error {
	query := `UPDATE conversations SET customer_avatar = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.DB.Exec(query, avatarURL, convID)
	return err
}
