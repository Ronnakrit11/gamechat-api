package telegram

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/botdefaults"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(account *TelegramAccount) error {
	query := `
		INSERT INTO telegram_accounts (id, tenant_id, owner_user_id, name, phone, user_id_tg, username, first_name, last_name, session_data, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`
	_, err := r.db.DB.Exec(query,
		account.ID,
		account.TenantID,
		account.OwnerUserID,
		account.Name,
		account.Phone,
		account.UserID,
		account.Username,
		account.FirstName,
		account.LastName,
		account.SessionData,
		account.Status,
		account.CreatedAt,
		account.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByTenantID(tenantID string) ([]*TelegramAccount, error) {
	return r.GetByOwnerUserID(tenantID)
}

func (r *Repository) GetByOwnerUserID(ownerUserID string) ([]*TelegramAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(owner_user_id::text, ''), name, phone, user_id_tg, username, first_name, last_name, session_data, status, created_at, updated_at
		FROM telegram_accounts
		WHERE owner_user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, ownerUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*TelegramAccount
	for rows.Next() {
		account := &TelegramAccount{}
		if err := rows.Scan(
			&account.ID,
			&account.TenantID,
			&account.OwnerUserID,
			&account.Name,
			&account.Phone,
			&account.UserID,
			&account.Username,
			&account.FirstName,
			&account.LastName,
			&account.SessionData,
			&account.Status,
			&account.CreatedAt,
			&account.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, nil
}

func (r *Repository) GetByID(id string) (*TelegramAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(owner_user_id::text, ''), name, phone, user_id_tg, username, first_name, last_name, session_data, status, created_at, updated_at
		FROM telegram_accounts
		WHERE id = $1
	`
	account := &TelegramAccount{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&account.ID,
		&account.TenantID,
		&account.OwnerUserID,
		&account.Name,
		&account.Phone,
		&account.UserID,
		&account.Username,
		&account.FirstName,
		&account.LastName,
		&account.SessionData,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *Repository) GetByUserID(userID int64) (*TelegramAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(owner_user_id::text, ''), name, phone, user_id_tg, username, first_name, last_name, session_data, status, created_at, updated_at
		FROM telegram_accounts
		WHERE user_id_tg = $1
	`
	account := &TelegramAccount{}
	err := r.db.DB.QueryRow(query, userID).Scan(
		&account.ID,
		&account.TenantID,
		&account.OwnerUserID,
		&account.Name,
		&account.Phone,
		&account.UserID,
		&account.Username,
		&account.FirstName,
		&account.LastName,
		&account.SessionData,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *Repository) GetByPhone(phone string) (*TelegramAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(owner_user_id::text, ''), name, phone, user_id_tg, username, first_name, last_name, session_data, status, created_at, updated_at
		FROM telegram_accounts
		WHERE phone = $1
	`
	account := &TelegramAccount{}
	err := r.db.DB.QueryRow(query, phone).Scan(
		&account.ID,
		&account.TenantID,
		&account.OwnerUserID,
		&account.Name,
		&account.Phone,
		&account.UserID,
		&account.Username,
		&account.FirstName,
		&account.LastName,
		&account.SessionData,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *Repository) UpdateSession(id string, sessionData []byte) error {
	query := `UPDATE telegram_accounts SET session_data = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.DB.Exec(query, sessionData, time.Now(), id)
	return err
}

func (r *Repository) Update(account *TelegramAccount) error {
	query := `
		UPDATE telegram_accounts
		SET name = $1, status = $2, updated_at = $3
		WHERE id = $4
	`
	_, err := r.db.DB.Exec(query, account.Name, account.Status, time.Now(), account.ID)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM telegram_accounts WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

func (r *Repository) GetOrCreateConversation(telegramAccountID string, chatID int64, customerID, customerName, customerAvatar, tenantID string) (*Conversation, error) {
	var conv Conversation
	query := `
		SELECT id, tenant_id, telegram_account_id, customer_id, customer_name, 
		       COALESCE(customer_avatar, ''), chat_id, COALESCE(last_message, ''), 
		       COALESCE(last_message_at, created_at), unread_count, status, created_at, updated_at
		FROM conversations
		WHERE telegram_account_id = $1 AND chat_id = $2
	`
	err := r.db.DB.QueryRow(query, telegramAccountID, chatID).Scan(
		&conv.ID, &conv.TenantID, &conv.TelegramAccountID, &conv.CustomerID, &conv.CustomerName,
		&conv.CustomerAvatar, &conv.ChatID, &conv.LastMessage, &conv.LastMessageAt,
		&conv.UnreadCount, &conv.Status, &conv.CreatedAt, &conv.UpdatedAt,
	)
	if err == nil {
		if customerName != "" && customerName != conv.CustomerName {
			r.db.DB.Exec(`UPDATE conversations SET customer_name = $1, updated_at = $2 WHERE id = $3`,
				customerName, time.Now(), conv.ID)
			conv.CustomerName = customerName
		}
		if customerAvatar != "" && customerAvatar != conv.CustomerAvatar {
			r.db.DB.Exec(`UPDATE conversations SET customer_avatar = $1, updated_at = $2 WHERE id = $3`,
				customerAvatar, time.Now(), conv.ID)
			conv.CustomerAvatar = customerAvatar
		}
		return &conv, nil
	}

	conv = Conversation{
		ID:                uuid.New().String(),
		TenantID:          tenantID,
		TelegramAccountID: telegramAccountID,
		CustomerID:        customerID,
		CustomerName:      customerName,
		CustomerAvatar:    customerAvatar,
		ChatID:            chatID,
		UnreadCount:       0,
		Status:            "open",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	botEnabled, aiEnabled := botdefaults.Lookup(r.db, tenantID, "telegram", telegramAccountID)

	insertQuery := `
		INSERT INTO conversations (id, tenant_id, telegram_account_id, customer_id, customer_name, customer_avatar, chat_id, platform, unread_count, status, bot_enabled, ai_auto_reply_enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'telegram', $8, $9, $10, $11, $12, $13)
	`
	_, err = r.db.DB.Exec(insertQuery,
		conv.ID, conv.TenantID, conv.TelegramAccountID, conv.CustomerID, conv.CustomerName,
		conv.CustomerAvatar, conv.ChatID, conv.UnreadCount, conv.Status, botEnabled, aiEnabled, conv.CreatedAt, conv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &conv, nil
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
		msg.Timestamp,
	)
	return err
}

func (r *Repository) UpdateLastMessage(conversationID, lastMessage string) error {
	query := `
		UPDATE conversations 
		SET last_message = $1, last_message_at = $2, unread_count = unread_count + 1, updated_at = $2
		WHERE id = $3
	`
	_, err := r.db.DB.Exec(query, lastMessage, time.Now(), conversationID)
	return err
}

func (r *Repository) GetConversationByID(id string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, telegram_account_id, customer_id, customer_name,
		       COALESCE(customer_avatar, ''), chat_id, COALESCE(last_message, ''),
		       COALESCE(last_message_at, created_at), unread_count, status, created_at, updated_at
		FROM conversations
		WHERE id = $1
	`
	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&conv.ID, &conv.TenantID, &conv.TelegramAccountID, &conv.CustomerID, &conv.CustomerName,
		&conv.CustomerAvatar, &conv.ChatID, &conv.LastMessage, &conv.LastMessageAt,
		&conv.UnreadCount, &conv.Status, &conv.CreatedAt, &conv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return conv, nil
}

func (r *Repository) GetByBotID(botID string) (*TelegramAccount, error) {
	// For MTProto-based Telegram, we use the account ID directly
	return r.GetByID(botID)
}

func (r *Repository) ListAll() ([]*TelegramAccount, error) {
	query := `
		SELECT id, tenant_id, COALESCE(owner_user_id::text, ''), name, phone, user_id_tg, username, first_name, last_name, session_data, status, created_at, updated_at
		FROM telegram_accounts
		WHERE status = 'active'
		ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*TelegramAccount
	for rows.Next() {
		account := &TelegramAccount{}
		if err := rows.Scan(
			&account.ID,
			&account.TenantID,
			&account.OwnerUserID,
			&account.Name,
			&account.Phone,
			&account.UserID,
			&account.Username,
			&account.FirstName,
			&account.LastName,
			&account.SessionData,
			&account.Status,
			&account.CreatedAt,
			&account.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, nil
}
