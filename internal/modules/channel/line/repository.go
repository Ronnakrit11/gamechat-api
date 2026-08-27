package line

import (
	"errors"
	"strings"
	"time"

	"github.com/ronnakrit/chat-api/internal/modules/botdefaults"
	"github.com/ronnakrit/chat-api/internal/storage"
)

var ErrDuplicateMessage = errors.New("duplicate message")

type LineAccount struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	UserID        string    `json:"user_id"`
	Name          string    `json:"name"`
	ChannelID     string    `json:"channel_id"`
	ChannelSecret string    `json:"channel_secret,omitempty"`
	AccessToken   string    `json:"access_token,omitempty"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Conversation struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	LineAccountID   string    `json:"line_account_id"`
	LineAccountName string    `json:"line_account_name"`
	CustomerID      string    `json:"customer_id"`
	CustomerName    string    `json:"customer_name"`
	CustomerAvatar  string    `json:"customer_avatar,omitempty"`
	LastMessage     string    `json:"last_message,omitempty"`
	LastMessageAt   time.Time `json:"last_message_at,omitempty"`
	UnreadCount     int       `json:"unread_count"`
	Status          string    `json:"status"`
	IsGroup         bool      `json:"is_group"`
	GroupID         string    `json:"group_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Message struct {
	ID             string    `json:"id"`
	ExternalID     string    `json:"externalId,omitempty"`
	ConversationID string    `json:"conversationId"`
	Content        string    `json:"content"`
	ImageURL       string    `json:"imageUrl,omitempty"`
	StickerURL     string    `json:"stickerUrl,omitempty"`
	Sender         string    `json:"sender"`
	SenderName     string    `json:"senderName,omitempty"`
	SenderAvatar   string    `json:"senderAvatar,omitempty"`
	Status         string    `json:"status"`
	ReplyToken     string    `json:"-"`
	CreatedAt      time.Time `json:"timestamp"`
}

type QuickReply struct {
	ID            string    `json:"id"`
	LineAccountID string    `json:"lineAccountId"`
	Title         string    `json:"title"`
	Content       string    `json:"content"`
	SortOrder     int       `json:"sortOrder"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(userID string) ([]*LineAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, channel_id, status, created_at, updated_at
		FROM line_accounts
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*LineAccount
	for rows.Next() {
		account := &LineAccount{}
		if err := rows.Scan(
			&account.ID, &account.TenantID, &account.UserID, &account.Name, &account.ChannelID,
			&account.Status, &account.CreatedAt, &account.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

func (r *Repository) ListByTenantID(tenantID string) ([]*LineAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, channel_id, status, created_at, updated_at
		FROM line_accounts
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*LineAccount
	for rows.Next() {
		account := &LineAccount{}
		if err := rows.Scan(
			&account.ID, &account.TenantID, &account.UserID, &account.Name, &account.ChannelID,
			&account.Status, &account.CreatedAt, &account.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

func (r *Repository) Create(account *LineAccount) error {
	query := `
		INSERT INTO line_accounts (id, tenant_id, user_id, name, channel_id, channel_secret, access_token, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.DB.Exec(query,
		account.ID, account.TenantID, account.UserID, account.Name, account.ChannelID,
		account.ChannelSecret, account.AccessToken, account.Status,
		account.CreatedAt, account.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(userID, id string) (*LineAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, channel_id, channel_secret, access_token, status, created_at, updated_at
		FROM line_accounts
		WHERE id = $1 AND user_id = $2
	`

	account := &LineAccount{}
	err := r.db.DB.QueryRow(query, id, userID).Scan(
		&account.ID, &account.TenantID, &account.UserID, &account.Name, &account.ChannelID,
		&account.ChannelSecret, &account.AccessToken, &account.Status,
		&account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (r *Repository) GetByIDWithSecret(id string) (*LineAccount, error) {
	query := `
		SELECT id, tenant_id, name, channel_id, channel_secret, access_token, status, created_at, updated_at
		FROM line_accounts
		WHERE id = $1
	`

	account := &LineAccount{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&account.ID, &account.TenantID, &account.Name, &account.ChannelID,
		&account.ChannelSecret, &account.AccessToken, &account.Status,
		&account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (r *Repository) GetByChannelID(userID, channelID string) (*LineAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, channel_id, status, created_at, updated_at
		FROM line_accounts
		WHERE channel_id = $1 AND user_id = $2
	`

	account := &LineAccount{}
	err := r.db.DB.QueryRow(query, channelID, userID).Scan(
		&account.ID, &account.TenantID, &account.UserID, &account.Name, &account.ChannelID,
		&account.Status, &account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (r *Repository) GetByChannelIDGlobal(channelID string) (*LineAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, channel_id, status, created_at, updated_at
		FROM line_accounts
		WHERE channel_id = $1
	`

	account := &LineAccount{}
	err := r.db.DB.QueryRow(query, channelID).Scan(
		&account.ID, &account.TenantID, &account.UserID, &account.Name, &account.ChannelID,
		&account.Status, &account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (r *Repository) Update(account *LineAccount) error {
	query := `
		UPDATE line_accounts
		SET name = $1, channel_id = $2, channel_secret = $3, access_token = $4, updated_at = $5
		WHERE id = $6 AND user_id = $7
	`

	_, err := r.db.DB.Exec(query,
		account.Name, account.ChannelID, account.ChannelSecret, account.AccessToken,
		account.UpdatedAt, account.ID, account.UserID,
	)
	return err
}

func (r *Repository) Delete(userID, id string) error {
	query := `DELETE FROM line_accounts WHERE id = $1 AND user_id = $2`
	_, err := r.db.DB.Exec(query, id, userID)
	return err
}

func (r *Repository) GetConversationByLineUserID(lineAccountID, lineUserID string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, line_account_id, customer_id, customer_name, 
		       COALESCE(customer_avatar, ''), COALESCE(last_message, ''), 
		       COALESCE(last_message_at, created_at), unread_count, status, 
		       COALESCE(is_group, false), COALESCE(group_id, ''),
		       created_at, updated_at
		FROM conversations
		WHERE line_account_id = $1 AND customer_id = $2
	`

	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, lineAccountID, lineUserID).Scan(
		&conv.ID, &conv.TenantID, &conv.LineAccountID, &conv.CustomerID,
		&conv.CustomerName, &conv.CustomerAvatar, &conv.LastMessage, &conv.LastMessageAt,
		&conv.UnreadCount, &conv.Status, &conv.IsGroup, &conv.GroupID,
		&conv.CreatedAt, &conv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return conv, nil
}

func (r *Repository) CreateConversation(conv *Conversation) error {
	query := `
		INSERT INTO conversations (id, tenant_id, line_account_id, customer_id, customer_name, status, unread_count, is_group, group_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.DB.Exec(query,
		conv.ID, conv.TenantID, conv.LineAccountID, conv.CustomerID,
		conv.CustomerName, conv.Status, conv.UnreadCount, conv.IsGroup, conv.GroupID,
		conv.CreatedAt, conv.UpdatedAt,
	)
	return err
}

func (r *Repository) GetConversationByID(id string) (*Conversation, error) {
	query := `
		SELECT c.id, c.tenant_id, c.line_account_id, la.name, c.customer_id, c.customer_name, 
		       COALESCE(c.customer_avatar, ''), COALESCE(c.last_message, ''), 
		       COALESCE(c.last_message_at, c.created_at), c.unread_count, c.status, 
		       COALESCE(c.is_group, false), COALESCE(c.group_id, ''),
		       c.created_at, c.updated_at
		FROM conversations c
		JOIN line_accounts la ON c.line_account_id = la.id
		WHERE c.id = $1
	`

	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&conv.ID, &conv.TenantID, &conv.LineAccountID, &conv.LineAccountName,
		&conv.CustomerID, &conv.CustomerName, &conv.CustomerAvatar,
		&conv.LastMessage, &conv.LastMessageAt, &conv.UnreadCount,
		&conv.Status, &conv.IsGroup, &conv.GroupID,
		&conv.CreatedAt, &conv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return conv, nil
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

func (r *Repository) CreateMessageWithImage(msg *Message) error {
	// Handle duplicate external_id gracefully for incoming messages
	if msg.ExternalID != "" {
		exists, err := r.MessageExistsByExternalID(msg.ExternalID)
		if err != nil {
			return err
		}
		if exists {
			return ErrDuplicateMessage
		}
	}

	// Use NULL for empty external_id to avoid unique constraint issues
	var externalID interface{}
	if msg.ExternalID != "" {
		externalID = msg.ExternalID
	} else {
		externalID = nil
	}

	query := `
		INSERT INTO messages (id, conversation_id, content, image_url, sender, status, external_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.DB.Exec(query,
		msg.ID, msg.ConversationID, msg.Content, msg.ImageURL, msg.Sender, msg.Status, externalID, msg.CreatedAt,
	)
	if err != nil {
		// Handle race condition
		if strings.Contains(err.Error(), "idx_messages_external_id") || strings.Contains(err.Error(), "duplicate key") {
			return ErrDuplicateMessage
		}
		return err
	}
	return nil
}

func (r *Repository) CreateMessageWithImageAndSticker(msg *Message) error {
	// Handle duplicate external_id gracefully
	// First check if message already exists to avoid constraint violation
	if msg.ExternalID != "" {
		exists, err := r.MessageExistsByExternalID(msg.ExternalID)
		if err != nil {
			return err
		}
		if exists {
			return ErrDuplicateMessage
		}
	}

	// Use NULL for empty external_id to avoid unique constraint issues
	var externalID interface{}
	if msg.ExternalID != "" {
		externalID = msg.ExternalID
	} else {
		externalID = nil
	}

	query := `
		INSERT INTO messages (id, conversation_id, content, image_url, sticker_url, sender, sender_name, sender_avatar, status, external_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.DB.Exec(query,
		msg.ID, msg.ConversationID, msg.Content, msg.ImageURL, msg.StickerURL, msg.Sender, msg.SenderName, msg.SenderAvatar, msg.Status, externalID, msg.CreatedAt,
	)
	if err != nil {
		// Handle race condition: if duplicate key error, treat as duplicate message
		if strings.Contains(err.Error(), "idx_messages_external_id") || strings.Contains(err.Error(), "duplicate key") {
			return ErrDuplicateMessage
		}
		return err
	}
	return nil
}

func (r *Repository) MessageExistsByExternalID(externalID string) (bool, error) {
	if externalID == "" {
		return false, nil
	}
	query := `SELECT EXISTS(SELECT 1 FROM messages WHERE external_id = $1)`
	var exists bool
	err := r.db.DB.QueryRow(query, externalID).Scan(&exists)
	return exists, err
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

func (r *Repository) CreateConversationWithAvatar(conv *Conversation) error {
	botEnabled, aiEnabled := botdefaults.Lookup(r.db, conv.TenantID, "line", conv.LineAccountID)

	query := `
		INSERT INTO conversations (id, tenant_id, line_account_id, customer_id, customer_name, customer_avatar, status, unread_count, is_group, group_id, bot_enabled, ai_auto_reply_enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err := r.db.DB.Exec(query,
		conv.ID, conv.TenantID, conv.LineAccountID, conv.CustomerID,
		conv.CustomerName, conv.CustomerAvatar, conv.Status, conv.UnreadCount,
		conv.IsGroup, conv.GroupID, botEnabled, aiEnabled, conv.CreatedAt, conv.UpdatedAt,
	)
	return err
}

func (r *Repository) SaveReplyToken(conversationID, replyToken string) error {
	query := `
		UPDATE conversations
		SET metadata = jsonb_set(COALESCE(metadata, '{}'), '{reply_token}', to_jsonb($1::text))
		WHERE id = $2
	`
	_, err := r.db.DB.Exec(query, replyToken, conversationID)
	return err
}

func (r *Repository) GetLatestReplyToken(conversationID string) string {
	query := `
		SELECT metadata->>'reply_token'
		FROM conversations
		WHERE id = $1 AND metadata->>'reply_token' IS NOT NULL
	`
	var token string
	r.db.DB.QueryRow(query, conversationID).Scan(&token)
	return token
}

func (r *Repository) ClearReplyToken(conversationID string) error {
	query := `
		UPDATE conversations
		SET metadata = metadata - 'reply_token'
		WHERE id = $1
	`
	_, err := r.db.DB.Exec(query, conversationID)
	return err
}

// GetConversationsWithoutAvatar returns all LINE conversations without avatar
func (r *Repository) GetConversationsWithoutAvatar() ([]*Conversation, error) {
	query := `
		SELECT c.id, c.tenant_id, c.line_account_id, COALESCE(la.name, ''), c.customer_id, 
		       c.customer_name, COALESCE(c.customer_avatar, ''), COALESCE(c.last_message, ''),
		       COALESCE(c.last_message_at, c.created_at), c.unread_count, c.status,
		       c.created_at, c.updated_at
		FROM conversations c
		LEFT JOIN line_accounts la ON c.line_account_id = la.id
		WHERE c.line_account_id IS NOT NULL 
		  AND (c.customer_avatar IS NULL OR c.customer_avatar = '')
	`

	rows, err := r.db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []*Conversation
	for rows.Next() {
		conv := &Conversation{}
		err := rows.Scan(
			&conv.ID, &conv.TenantID, &conv.LineAccountID, &conv.LineAccountName,
			&conv.CustomerID, &conv.CustomerName, &conv.CustomerAvatar,
			&conv.LastMessage, &conv.LastMessageAt, &conv.UnreadCount,
			&conv.Status, &conv.CreatedAt, &conv.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		conversations = append(conversations, conv)
	}

	return conversations, nil
}

func (r *Repository) UpdateConversationProfile(conversationID, customerName, customerAvatar string) error {
	query := `
		UPDATE conversations
		SET customer_name = $1, customer_avatar = $2, updated_at = $3
		WHERE id = $4
	`
	_, err := r.db.DB.Exec(query, customerName, customerAvatar, time.Now(), conversationID)
	return err
}

// Quick Reply CRUD

func (r *Repository) ListQuickReplies(lineAccountID string) ([]*QuickReply, error) {
	query := `
		SELECT id, line_account_id, title, content, sort_order, created_at, updated_at
		FROM quick_replies
		WHERE line_account_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.db.DB.Query(query, lineAccountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var replies []*QuickReply
	for rows.Next() {
		var qr QuickReply
		if err := rows.Scan(&qr.ID, &qr.LineAccountID, &qr.Title, &qr.Content, &qr.SortOrder, &qr.CreatedAt, &qr.UpdatedAt); err != nil {
			return nil, err
		}
		replies = append(replies, &qr)
	}
	return replies, nil
}

func (r *Repository) CreateQuickReply(qr *QuickReply) error {
	query := `
		INSERT INTO quick_replies (id, line_account_id, title, content, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.DB.Exec(query, qr.ID, qr.LineAccountID, qr.Title, qr.Content, qr.SortOrder, qr.CreatedAt, qr.UpdatedAt)
	return err
}

func (r *Repository) GetQuickReply(id string) (*QuickReply, error) {
	query := `
		SELECT id, line_account_id, title, content, sort_order, created_at, updated_at
		FROM quick_replies
		WHERE id = $1
	`
	var qr QuickReply
	err := r.db.DB.QueryRow(query, id).Scan(&qr.ID, &qr.LineAccountID, &qr.Title, &qr.Content, &qr.SortOrder, &qr.CreatedAt, &qr.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &qr, nil
}

func (r *Repository) UpdateQuickReply(qr *QuickReply) error {
	query := `
		UPDATE quick_replies
		SET title = $1, content = $2, sort_order = $3, updated_at = $4
		WHERE id = $5
	`
	_, err := r.db.DB.Exec(query, qr.Title, qr.Content, qr.SortOrder, time.Now(), qr.ID)
	return err
}

func (r *Repository) DeleteQuickReply(id string) error {
	query := `DELETE FROM quick_replies WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}
