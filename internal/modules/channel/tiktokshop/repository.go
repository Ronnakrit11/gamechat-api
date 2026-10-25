package tiktokshop

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type TikTokShopAccount struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	Name           string     `json:"name"`
	AppKey         string     `json:"app_key,omitempty"`
	AppSecret      string     `json:"app_secret,omitempty"`
	AccessToken    string     `json:"access_token,omitempty"`
	RefreshToken   string     `json:"refresh_token,omitempty"`
	ShopID         string     `json:"shop_id,omitempty"`
	ShopCipher     string     `json:"shop_cipher,omitempty"`
	ShopName       string     `json:"shop_name,omitempty"`
	TokenExpiresAt *time.Time `json:"token_expires_at,omitempty"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type Conversation struct {
	ID                    string    `json:"id"`
	TenantID              string    `json:"tenant_id"`
	TikTokShopAccountID   string    `json:"tiktok_shop_account_id"`
	TikTokShopAccountName string    `json:"tiktok_shop_account_name"`
	CustomerID            string    `json:"customer_id"`
	CustomerName          string    `json:"customer_name"`
	CustomerAvatar        string    `json:"customer_avatar,omitempty"`
	LastMessage           string    `json:"last_message,omitempty"`
	LastMessageAt         time.Time `json:"last_message_at,omitempty"`
	UnreadCount           int       `json:"unread_count"`
	Status                string    `json:"status"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	Content        string    `json:"content"`
	ImageURL       string    `json:"imageUrl,omitempty"`
	Sender         string    `json:"sender"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"timestamp"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(tenantID string) ([]*TikTokShopAccount, error) {
	query := `
		SELECT id, tenant_id, name, shop_id, shop_name, status, created_at, updated_at
		FROM tiktok_shop_accounts
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*TikTokShopAccount
	for rows.Next() {
		account := &TikTokShopAccount{}
		var shopID, shopName *string
		if err := rows.Scan(
			&account.ID, &account.TenantID, &account.Name, &shopID, &shopName,
			&account.Status, &account.CreatedAt, &account.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if shopID != nil {
			account.ShopID = *shopID
		}
		if shopName != nil {
			account.ShopName = *shopName
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

func (r *Repository) Create(account *TikTokShopAccount) error {
	query := `
		INSERT INTO tiktok_shop_accounts (id, tenant_id, name, app_key, app_secret, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.DB.Exec(query,
		account.ID, account.TenantID, account.Name, account.AppKey,
		account.AppSecret, account.Status, account.CreatedAt, account.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*TikTokShopAccount, error) {
	query := `
		SELECT id, tenant_id, name, app_key, app_secret, access_token, refresh_token, 
		       shop_id, shop_cipher, shop_name, token_expires_at, status, created_at, updated_at
		FROM tiktok_shop_accounts
		WHERE id = $1 AND tenant_id = $2
	`

	account := &TikTokShopAccount{}
	var appKey, appSecret, accessToken, refreshToken, shopID, shopCipher, shopName *string
	var tokenExpiresAt *time.Time
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&account.ID, &account.TenantID, &account.Name, &appKey, &appSecret,
		&accessToken, &refreshToken, &shopID, &shopCipher, &shopName,
		&tokenExpiresAt, &account.Status, &account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if appKey != nil {
		account.AppKey = *appKey
	}
	if appSecret != nil {
		account.AppSecret = *appSecret
	}
	if accessToken != nil {
		account.AccessToken = *accessToken
	}
	if refreshToken != nil {
		account.RefreshToken = *refreshToken
	}
	if shopID != nil {
		account.ShopID = *shopID
	}
	if shopCipher != nil {
		account.ShopCipher = *shopCipher
	}
	if shopName != nil {
		account.ShopName = *shopName
	}
	if tokenExpiresAt != nil {
		account.TokenExpiresAt = tokenExpiresAt
	}

	return account, nil
}

func (r *Repository) GetByIDWithSecret(id string) (*TikTokShopAccount, error) {
	query := `
		SELECT id, tenant_id, name, app_key, app_secret, access_token, refresh_token, 
		       shop_id, shop_cipher, shop_name, token_expires_at, status, created_at, updated_at
		FROM tiktok_shop_accounts
		WHERE id = $1
	`

	account := &TikTokShopAccount{}
	var appKey, appSecret, accessToken, refreshToken, shopID, shopCipher, shopName *string
	var tokenExpiresAt *time.Time
	err := r.db.DB.QueryRow(query, id).Scan(
		&account.ID, &account.TenantID, &account.Name, &appKey, &appSecret,
		&accessToken, &refreshToken, &shopID, &shopCipher, &shopName,
		&tokenExpiresAt, &account.Status, &account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if appKey != nil {
		account.AppKey = *appKey
	}
	if appSecret != nil {
		account.AppSecret = *appSecret
	}
	if accessToken != nil {
		account.AccessToken = *accessToken
	}
	if refreshToken != nil {
		account.RefreshToken = *refreshToken
	}
	if shopID != nil {
		account.ShopID = *shopID
	}
	if shopCipher != nil {
		account.ShopCipher = *shopCipher
	}
	if shopName != nil {
		account.ShopName = *shopName
	}
	if tokenExpiresAt != nil {
		account.TokenExpiresAt = tokenExpiresAt
	}

	return account, nil
}

func (r *Repository) Update(account *TikTokShopAccount) error {
	query := `
		UPDATE tiktok_shop_accounts
		SET name = $1, app_key = $2, app_secret = $3, updated_at = $4
		WHERE id = $5 AND tenant_id = $6
	`

	_, err := r.db.DB.Exec(query,
		account.Name, account.AppKey, account.AppSecret,
		account.UpdatedAt, account.ID, account.TenantID,
	)
	return err
}

func (r *Repository) UpdateTokens(id, accessToken, refreshToken, shopID, shopCipher, shopName string, expiresAt time.Time) error {
	query := `
		UPDATE tiktok_shop_accounts
		SET access_token = $1, refresh_token = $2, shop_id = $3, shop_cipher = $4, 
		    shop_name = $5, token_expires_at = $6, status = 'active', updated_at = $7
		WHERE id = $8
	`

	_, err := r.db.DB.Exec(query,
		accessToken, refreshToken, shopID, shopCipher, shopName, expiresAt, time.Now(), id,
	)
	return err
}

// GetByShopID returns the most recently connected account for a TikTok shop (webhooks identify shops, not accounts).
func (r *Repository) GetByShopID(shopID string) (*TikTokShopAccount, error) {
	var id string
	err := r.db.DB.QueryRow(`SELECT id FROM tiktok_shop_accounts WHERE shop_id = $1 AND status = 'active' ORDER BY updated_at DESC LIMIT 1`, shopID).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetByIDWithSecret(id)
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM tiktok_shop_accounts WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) GetOrCreateConversation(tenantID, customerID, customerName, customerAvatar, tiktokShopAccountID string) (string, error) {
	// Try to find existing conversation
	query := `
		SELECT id FROM conversations 
		WHERE tiktok_shop_account_id = $1 AND customer_id = $2
	`
	var conversationID string
	err := r.db.DB.QueryRow(query, tiktokShopAccountID, customerID).Scan(&conversationID)
	if err == nil {
		return conversationID, nil
	}

	// Create new conversation
	conversationID = generateUUID()
	now := time.Now()
	insertQuery := `
		INSERT INTO conversations (id, tenant_id, tiktok_shop_account_id, customer_id, customer_name, customer_avatar, status, unread_count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'open', 0, $7, $8)
	`
	_, err = r.db.DB.Exec(insertQuery, conversationID, tenantID, tiktokShopAccountID, customerID, customerName, customerAvatar, now, now)
	if err != nil {
		return "", err
	}

	return conversationID, nil
}

func (r *Repository) CreateMessage(msg *Message) error {
	query := `
		INSERT INTO messages (id, conversation_id, content, sender, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.DB.Exec(query,
		msg.ID, msg.ConversationID, msg.Content, msg.Sender, msg.Status, msg.CreatedAt,
	)
	return err
}

func (r *Repository) UpdateConversationLastMessage(conversationID, content string) error {
	query := `
		UPDATE conversations
		SET last_message = $1, last_message_at = $2, unread_count = unread_count + 1, updated_at = $2
		WHERE id = $3
	`

	_, err := r.db.DB.Exec(query, content, time.Now(), conversationID)
	return err
}

func (r *Repository) GetConversationByID(id string) (*Conversation, error) {
	query := `
		SELECT c.id, c.tenant_id, c.tiktok_shop_account_id, t.name, c.customer_id, c.customer_name, 
		       COALESCE(c.customer_avatar, ''), COALESCE(c.last_message, ''), 
		       COALESCE(c.last_message_at, c.created_at), c.unread_count, c.status, 
		       c.created_at, c.updated_at
		FROM conversations c
		JOIN tiktok_shop_accounts t ON c.tiktok_shop_account_id = t.id
		WHERE c.id = $1
	`

	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&conv.ID, &conv.TenantID, &conv.TikTokShopAccountID, &conv.TikTokShopAccountName,
		&conv.CustomerID, &conv.CustomerName, &conv.CustomerAvatar,
		&conv.LastMessage, &conv.LastMessageAt, &conv.UnreadCount,
		&conv.Status, &conv.CreatedAt, &conv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return conv, nil
}

func generateUUID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
