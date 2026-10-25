package instagram

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// Instagram Account methods
func (r *Repository) List(tenantID string) ([]*InstagramAccount, error) {
	return r.ListByUserID(tenantID)
}

func (r *Repository) ListByUserID(userID string) ([]*InstagramAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, instagram_account_id, username, access_token, status, created_at, updated_at
		FROM instagram_accounts
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*InstagramAccount
	for rows.Next() {
		account := &InstagramAccount{}
		if err := rows.Scan(
			&account.ID, &account.TenantID, &account.UserID, &account.Name,
			&account.InstagramAccountID, &account.Username,
			&account.AccessToken, &account.Status,
			&account.CreatedAt, &account.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

func (r *Repository) GetByID(id string) (*InstagramAccount, error) {
	query := `
		SELECT id, tenant_id, name, instagram_account_id, username, access_token, status, created_at, updated_at
		FROM instagram_accounts
		WHERE id = $1
	`

	account := &InstagramAccount{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&account.ID, &account.TenantID, &account.Name,
		&account.InstagramAccountID, &account.Username,
		&account.AccessToken, &account.Status,
		&account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (r *Repository) GetByInstagramAccountID(instagramAccountID string) (*InstagramAccount, error) {
	query := `
		SELECT id, tenant_id, name, instagram_account_id, username, access_token, status, created_at, updated_at
		FROM instagram_accounts
		WHERE instagram_account_id = $1
	`

	account := &InstagramAccount{}
	err := r.db.DB.QueryRow(query, instagramAccountID).Scan(
		&account.ID, &account.TenantID, &account.Name,
		&account.InstagramAccountID, &account.Username,
		&account.AccessToken, &account.Status,
		&account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (r *Repository) Create(account *InstagramAccount) error {
	query := `
		INSERT INTO instagram_accounts (id, tenant_id, user_id, name, instagram_account_id, username, access_token, status, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	now := time.Now()
	return r.db.DB.QueryRow(
		query,
		account.TenantID, account.UserID, account.Name, account.InstagramAccountID,
		account.Username, account.AccessToken, account.Status,
		now, now,
	).Scan(&account.ID, &account.CreatedAt, &account.UpdatedAt)
}

// Upsert stores a connected account, replacing the token/owner when the same Instagram
// account is reconnected (e.g. moving from Facebook Login to Instagram Login).
func (r *Repository) Upsert(account *InstagramAccount) error {
	query := `
		INSERT INTO instagram_accounts (id, tenant_id, user_id, name, instagram_account_id, username, access_token, status, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $8)
		ON CONFLICT (instagram_account_id) DO UPDATE
		SET tenant_id = EXCLUDED.tenant_id, user_id = EXCLUDED.user_id, name = EXCLUDED.name, username = EXCLUDED.username,
		    access_token = EXCLUDED.access_token, status = EXCLUDED.status, updated_at = EXCLUDED.updated_at
		RETURNING id, created_at, updated_at
	`
	return r.db.DB.QueryRow(query, account.TenantID, account.UserID, account.Name, account.InstagramAccountID,
		account.Username, account.AccessToken, account.Status, time.Now()).Scan(&account.ID, &account.CreatedAt, &account.UpdatedAt)
}

func (r *Repository) Update(account *InstagramAccount) error {
	query := `
		UPDATE instagram_accounts
		SET name = $1, username = $2, access_token = $3, status = $4, updated_at = $5
		WHERE id = $6
	`

	_, err := r.db.DB.Exec(query, account.Name, account.Username, account.AccessToken, account.Status, time.Now(), account.ID)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM instagram_accounts WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

// Conversation methods
func (r *Repository) GetOrCreateConversation(instagramAccountID, customerID, customerName, tenantID string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, instagram_account_id, customer_id, customer_name, COALESCE(customer_avatar, ''), platform, status, last_message, last_message_at, created_at, updated_at
		FROM conversations
		WHERE instagram_account_id = $1 AND customer_id = $2
	`

	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, instagramAccountID, customerID).Scan(
		&conv.ID, &conv.TenantID, &conv.InstagramAccountID,
		&conv.CustomerID, &conv.CustomerName, &conv.CustomerAvatar,
		&conv.Platform, &conv.Status, &conv.LastMessage,
		&conv.LastMessageAt, &conv.CreatedAt, &conv.UpdatedAt,
	)

	if err != nil {
		// Create new conversation
		insertQuery := `
			INSERT INTO conversations (id, tenant_id, instagram_account_id, customer_id, customer_name, platform, status, last_message, last_message_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, 'instagram', 'open', '', NOW())
			RETURNING id, tenant_id, instagram_account_id, customer_id, customer_name, platform, status, last_message, last_message_at, created_at, updated_at
		`

		err = r.db.DB.QueryRow(insertQuery, tenantID, instagramAccountID, customerID, customerName).Scan(
			&conv.ID, &conv.TenantID, &conv.InstagramAccountID,
			&conv.CustomerID, &conv.CustomerName,
			&conv.Platform, &conv.Status, &conv.LastMessage,
			&conv.LastMessageAt, &conv.CreatedAt, &conv.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
	}

	return conv, nil
}

// GetConversationTarget returns the Instagram account row ID and the customer's IG-scoped ID for a conversation.
func (r *Repository) GetConversationTarget(conversationID string) (accountID, customerID string, err error) {
	err = r.db.DB.QueryRow(`SELECT COALESCE(instagram_account_id::text, ''), customer_id FROM conversations WHERE id = $1`, conversationID).Scan(&accountID, &customerID)
	return
}

func (r *Repository) UpdateLastMessage(conversationID, message string) error {
	query := `
		UPDATE conversations
		SET last_message = $1, last_message_at = $2, unread_count = unread_count + 1, updated_at = $2
		WHERE id = $3
	`
	_, err := r.db.DB.Exec(query, message, time.Now(), conversationID)
	return err
}

func (r *Repository) SaveMessage(msg *Message) error {
	query := `
		INSERT INTO messages (id, conversation_id, sender, content, image_url, created_at, status)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	return r.db.DB.QueryRow(
		query,
		msg.ConversationID, msg.Sender, msg.Content,
		msg.ImageURL, msg.Timestamp, msg.Status,
	).Scan(&msg.ID)
}
