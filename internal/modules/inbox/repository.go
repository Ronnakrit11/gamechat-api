package inbox

import (
	"strconv"
	"time"

	"github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type ConversationTag struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type Conversation struct {
	ID                    string            `json:"id"`
	TenantID              string            `json:"tenantId"`
	LineAccountID         string            `json:"lineAccountId,omitempty"`
	LineAccountName       string            `json:"lineAccountName,omitempty"`
	WhatsAppAccountID     string            `json:"whatsappAccountId,omitempty"`
	WhatsAppAccountName   string            `json:"whatsappAccountName,omitempty"`
	WAHAAccountID         string            `json:"wahaAccountId,omitempty"`
	WAHAAccountName       string            `json:"wahaAccountName,omitempty"`
	TikTokShopAccountID   string            `json:"tiktokShopAccountId,omitempty"`
	TikTokShopAccountName string            `json:"tiktokShopAccountName,omitempty"`
	FacebookPageID        string            `json:"facebookPageId,omitempty"`
	FacebookPageName      string            `json:"facebookPageName,omitempty"`
	InstagramAccountID    string            `json:"instagramAccountId,omitempty"`
	InstagramAccountName  string            `json:"instagramAccountName,omitempty"`
	TelegramAccountID     string            `json:"telegramAccountId,omitempty"`
	TelegramAccountName   string            `json:"telegramAccountName,omitempty"`
	Platform              string            `json:"platform"`
	CustomerID            string            `json:"customerId"`
	CustomerName          string            `json:"customerName"`
	CustomName            string            `json:"customName,omitempty"`
	CustomerAvatar        string            `json:"customerAvatar,omitempty"`
	LastMessage           string            `json:"lastMessage,omitempty"`
	LastMessageAt         time.Time         `json:"lastMessageAt,omitempty"`
	UnreadCount           int               `json:"unreadCount"`
	Status                string            `json:"status"`
	IsGroup               bool              `json:"isGroup"`
	GroupID               string            `json:"groupId,omitempty"`
	BotEnabled            bool              `json:"botEnabled"`
	AIAutoReplyEnabled    bool              `json:"aiAutoReplyEnabled"`
	Tags                  []ConversationTag `json:"tags,omitempty"`
	CreatedAt             time.Time         `json:"createdAt"`
	UpdatedAt             time.Time         `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	r := &Repository{db: db}
	r.EnsureCustomerInfoTable()
	return r
}

func (r *Repository) ListForAdmin(tenantID string, lineAccountIDs, wasenderAccountIDs, tiktokshopAccountIDs, facebookPageIDs, instagramAccountIDs, telegramAccountIDs, wahaAccountIDs []string) ([]*Conversation, error) {
	query := `
		SELECT c.id, c.tenant_id,
		       COALESCE(c.line_account_id::text, ''), COALESCE(la.name, ''),
		       COALESCE(COALESCE(c.whatsapp_account_id, c.wasender_account_id)::text, ''),
		       COALESCE(COALESCE(wa.name, ws.name), ''),
		       COALESCE(c.tiktok_shop_account_id::text, ''), COALESCE(ts.name, ''),
		       COALESCE(c.facebook_page_id::text, ''), COALESCE(fp.page_name, ''),
		       COALESCE(c.instagram_account_id::text, ''), COALESCE(ig.name, ''),
		       COALESCE(c.telegram_account_id::text, ''), COALESCE(tg.name, ''),
		       COALESCE(c.waha_account_id::text, ''), COALESCE(wah.name, ''),
		       COALESCE(c.platform, CASE
		           WHEN c.line_account_id IS NOT NULL THEN 'line'
		           WHEN c.wasender_account_id IS NOT NULL THEN 'wasender'
		           WHEN c.tiktok_shop_account_id IS NOT NULL THEN 'tiktokshop'
		           WHEN c.facebook_page_id IS NOT NULL THEN 'facebook'
		           WHEN c.instagram_account_id IS NOT NULL THEN 'instagram'
		           WHEN c.telegram_account_id IS NOT NULL THEN 'telegram'
		           ELSE 'whatsapp' END) as platform,
		       c.customer_id, c.customer_name, COALESCE(c.custom_name, ''),
		       COALESCE(c.customer_avatar, ''), COALESCE(c.last_message, ''),
		       COALESCE(c.last_message_at, c.created_at), c.unread_count, c.status,
		       COALESCE(c.is_group, false), COALESCE(c.group_id, ''),
		       COALESCE(c.bot_enabled, false),
		       COALESCE(c.ai_auto_reply_enabled, false),
		       c.created_at, c.updated_at
		FROM conversations c
		LEFT JOIN line_accounts la ON c.line_account_id = la.id
		LEFT JOIN whatsapp_accounts wa ON c.whatsapp_account_id = wa.id
		LEFT JOIN wasender_accounts ws ON c.wasender_account_id = ws.id
		LEFT JOIN tiktokshop_accounts ts ON c.tiktok_shop_account_id = ts.id
		LEFT JOIN facebook_pages fp ON c.facebook_page_id = fp.id
		LEFT JOIN instagram_accounts ig ON c.instagram_account_id = ig.id
		LEFT JOIN telegram_accounts tg ON c.telegram_account_id = tg.id
		LEFT JOIN waha_accounts wah ON c.waha_account_id = wah.id
		WHERE c.tenant_id = $1
	`
	args := []interface{}{tenantID}

	// Build channel filter
	var channelConditions []string
	argIndex := 2

	for _, id := range lineAccountIDs {
		channelConditions = append(channelConditions, "c.line_account_id = $"+itoa(argIndex))
		args = append(args, id)
		argIndex++
	}

	for _, id := range wasenderAccountIDs {
		channelConditions = append(channelConditions, "c.wasender_account_id = $"+itoa(argIndex))
		args = append(args, id)
		argIndex++
	}

	for _, id := range tiktokshopAccountIDs {
		channelConditions = append(channelConditions, "c.tiktok_shop_account_id = $"+itoa(argIndex))
		args = append(args, id)
		argIndex++
	}

	for _, id := range facebookPageIDs {
		channelConditions = append(channelConditions, "c.facebook_page_id = $"+itoa(argIndex))
		args = append(args, id)
		argIndex++
	}

	for _, id := range instagramAccountIDs {
		channelConditions = append(channelConditions, "c.instagram_account_id = $"+itoa(argIndex))
		args = append(args, id)
		argIndex++
	}

	for _, id := range telegramAccountIDs {
		channelConditions = append(channelConditions, "c.telegram_account_id = $"+itoa(argIndex))
		args = append(args, id)
		argIndex++
	}

	for _, id := range wahaAccountIDs {
		channelConditions = append(channelConditions, "c.waha_account_id = $"+itoa(argIndex))
		args = append(args, id)
		argIndex++
	}

	if len(channelConditions) > 0 {
		query += " AND (" + joinStrings(channelConditions, " OR ") + ")"
	} else {
		// No channels assigned, return empty
		return []*Conversation{}, nil
	}

	query += ` ORDER BY COALESCE(c.last_message_at, c.created_at) DESC LIMIT 500`

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []*Conversation
	for rows.Next() {
		conv := &Conversation{}
		if err := rows.Scan(
			&conv.ID, &conv.TenantID,
			&conv.LineAccountID, &conv.LineAccountName,
			&conv.WhatsAppAccountID, &conv.WhatsAppAccountName,
			&conv.TikTokShopAccountID, &conv.TikTokShopAccountName,
			&conv.FacebookPageID, &conv.FacebookPageName,
			&conv.InstagramAccountID, &conv.InstagramAccountName,
			&conv.TelegramAccountID, &conv.TelegramAccountName,
			&conv.WAHAAccountID, &conv.WAHAAccountName,
			&conv.Platform,
			&conv.CustomerID, &conv.CustomerName, &conv.CustomName, &conv.CustomerAvatar,
			&conv.LastMessage, &conv.LastMessageAt, &conv.UnreadCount,
			&conv.Status, &conv.IsGroup, &conv.GroupID,
			&conv.BotEnabled, &conv.AIAutoReplyEnabled,
			&conv.CreatedAt, &conv.UpdatedAt,
		); err != nil {
			return nil, err
		}
		conversations = append(conversations, conv)
	}

	return conversations, nil
}

func itoa(i int) string {
	return strconv.Itoa(i)
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

func (r *Repository) ListByUserID(userID, status string) ([]*Conversation, error) {
	query := `
		SELECT c.id, c.tenant_id,
		       COALESCE(c.line_account_id::text, ''), COALESCE(la.name, ''),
		       COALESCE(COALESCE(c.whatsapp_account_id, c.wasender_account_id)::text, ''),
		       COALESCE(COALESCE(wa.name, ws.name), ''),
		       COALESCE(c.tiktok_shop_account_id::text, ''), COALESCE(ts.name, ''),
		       COALESCE(c.facebook_page_id::text, ''), COALESCE(fp.page_name, ''),
		       COALESCE(c.instagram_account_id::text, ''), COALESCE(ig.name, ''),
		       COALESCE(c.telegram_account_id::text, ''), COALESCE(tg.name, ''),
		       COALESCE(c.waha_account_id::text, ''), COALESCE(wah.name, ''),
		       COALESCE(c.platform, CASE
		           WHEN c.line_account_id IS NOT NULL THEN 'line'
		           WHEN c.wasender_account_id IS NOT NULL THEN 'wasender'
		           WHEN c.tiktok_shop_account_id IS NOT NULL THEN 'tiktokshop'
		           WHEN c.facebook_page_id IS NOT NULL THEN 'facebook'
		           WHEN c.instagram_account_id IS NOT NULL THEN 'instagram'
		           WHEN c.telegram_account_id IS NOT NULL THEN 'telegram'
		           ELSE 'whatsapp' END) as platform,
		       c.customer_id, c.customer_name, COALESCE(c.custom_name, ''),
		       COALESCE(c.customer_avatar, ''), COALESCE(c.last_message, ''),
		       COALESCE(c.last_message_at, c.created_at), c.unread_count, c.status,
		       COALESCE(c.is_group, false), COALESCE(c.group_id, ''),
		       COALESCE(c.bot_enabled, false),
		       COALESCE(c.ai_auto_reply_enabled, false),
		       c.created_at, c.updated_at
		FROM conversations c
		LEFT JOIN line_accounts la ON c.line_account_id = la.id
		LEFT JOIN whatsapp_accounts wa ON c.whatsapp_account_id = wa.id
		LEFT JOIN wasender_accounts ws ON c.wasender_account_id = ws.id
		LEFT JOIN tiktokshop_accounts ts ON c.tiktok_shop_account_id = ts.id
		LEFT JOIN facebook_pages fp ON c.facebook_page_id = fp.id
		LEFT JOIN instagram_accounts ig ON c.instagram_account_id = ig.id
		LEFT JOIN telegram_accounts tg ON c.telegram_account_id = tg.id
		LEFT JOIN waha_accounts wah ON c.waha_account_id = wah.id
		WHERE (
			la.user_id = $1 OR
			fp.user_id = $1 OR
			ig.user_id = $1 OR
			wa.user_id = $1 OR
			wah.user_id = $1 OR
			tg.owner_user_id = $1
		)
	`
	args := []interface{}{userID}
	argIndex := 2

	if status != "" {
		query += ` AND c.status = $` + itoa(argIndex)
		args = append(args, status)
	}

	query += ` ORDER BY COALESCE(c.last_message_at, c.created_at) DESC LIMIT 500`

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []*Conversation
	for rows.Next() {
		conv := &Conversation{}
		if err := rows.Scan(
			&conv.ID, &conv.TenantID,
			&conv.LineAccountID, &conv.LineAccountName,
			&conv.WhatsAppAccountID, &conv.WhatsAppAccountName,
			&conv.TikTokShopAccountID, &conv.TikTokShopAccountName,
			&conv.FacebookPageID, &conv.FacebookPageName,
			&conv.InstagramAccountID, &conv.InstagramAccountName,
			&conv.TelegramAccountID, &conv.TelegramAccountName,
			&conv.WAHAAccountID, &conv.WAHAAccountName,
			&conv.Platform,
			&conv.CustomerID, &conv.CustomerName, &conv.CustomName, &conv.CustomerAvatar,
			&conv.LastMessage, &conv.LastMessageAt, &conv.UnreadCount,
			&conv.Status, &conv.IsGroup, &conv.GroupID,
			&conv.BotEnabled, &conv.AIAutoReplyEnabled,
			&conv.CreatedAt, &conv.UpdatedAt,
		); err != nil {
			return nil, err
		}
		conversations = append(conversations, conv)
	}

	return conversations, nil
}

func (r *Repository) List(tenantID, status, lineAccountID string) ([]*Conversation, error) {
	query := `
		SELECT c.id, c.tenant_id, 
		       COALESCE(c.line_account_id::text, ''), COALESCE(la.name, ''),
		       COALESCE(COALESCE(c.whatsapp_account_id, c.wasender_account_id)::text, ''), 
		       COALESCE(COALESCE(wa.name, ws.name), ''),
		       COALESCE(c.tiktok_shop_account_id::text, ''), COALESCE(ts.name, ''),
		       COALESCE(c.facebook_page_id::text, ''), COALESCE(fp.page_name, ''),
		       COALESCE(c.instagram_account_id::text, ''), COALESCE(ig.name, ''),
		       COALESCE(c.telegram_account_id::text, ''), COALESCE(tg.name, ''),
		       COALESCE(c.platform, CASE 
		           WHEN c.line_account_id IS NOT NULL THEN 'line' 
		           WHEN c.wasender_account_id IS NOT NULL THEN 'wasender' 
		           WHEN c.tiktok_shop_account_id IS NOT NULL THEN 'tiktokshop'
		           WHEN c.facebook_page_id IS NOT NULL THEN 'facebook'
		           WHEN c.instagram_account_id IS NOT NULL THEN 'instagram'
		           WHEN c.telegram_account_id IS NOT NULL THEN 'telegram'
		           ELSE 'whatsapp' END) as platform,
		       c.customer_id, c.customer_name, COALESCE(c.custom_name, ''),
		       COALESCE(c.customer_avatar, ''), COALESCE(c.last_message, ''), 
		       COALESCE(c.last_message_at, c.created_at), c.unread_count, c.status,
		       COALESCE(c.is_group, false), COALESCE(c.group_id, ''),
		       COALESCE(c.bot_enabled, false),
		       COALESCE(c.ai_auto_reply_enabled, false),
		       c.created_at, c.updated_at
		FROM conversations c
		LEFT JOIN line_accounts la ON c.line_account_id = la.id
		LEFT JOIN whatsapp_accounts wa ON c.whatsapp_account_id = wa.id
		LEFT JOIN wasender_accounts ws ON c.wasender_account_id = ws.id
		LEFT JOIN tiktokshop_accounts ts ON c.tiktok_shop_account_id = ts.id
		LEFT JOIN facebook_pages fp ON c.facebook_page_id = fp.id
		LEFT JOIN instagram_accounts ig ON c.instagram_account_id = ig.id
		LEFT JOIN telegram_accounts tg ON c.telegram_account_id = tg.id
		WHERE c.tenant_id = $1
	`
	args := []interface{}{tenantID}
	argIndex := 2

	if status != "" {
		query += ` AND c.status = $` + itoa(argIndex)
		args = append(args, status)
		argIndex++
	}

	if lineAccountID != "" {
		query += ` AND c.line_account_id = $` + itoa(argIndex)
		args = append(args, lineAccountID)
	}

	query += ` ORDER BY COALESCE(c.last_message_at, c.created_at) DESC LIMIT 500`

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []*Conversation
	for rows.Next() {
		conv := &Conversation{}
		if err := rows.Scan(
			&conv.ID, &conv.TenantID,
			&conv.LineAccountID, &conv.LineAccountName,
			&conv.WhatsAppAccountID, &conv.WhatsAppAccountName,
			&conv.TikTokShopAccountID, &conv.TikTokShopAccountName,
			&conv.FacebookPageID, &conv.FacebookPageName,
			&conv.InstagramAccountID, &conv.InstagramAccountName,
			&conv.TelegramAccountID, &conv.TelegramAccountName,
			&conv.Platform,
			&conv.CustomerID, &conv.CustomerName, &conv.CustomName, &conv.CustomerAvatar,
			&conv.LastMessage, &conv.LastMessageAt, &conv.UnreadCount,
			&conv.Status, &conv.IsGroup, &conv.GroupID,
			&conv.BotEnabled, &conv.AIAutoReplyEnabled,
			&conv.CreatedAt, &conv.UpdatedAt,
		); err != nil {
			return nil, err
		}
		conversations = append(conversations, conv)
	}

	return conversations, nil
}

func (r *Repository) GetByID(tenantID, id string) (*Conversation, error) {
	query := `
		SELECT c.id, c.tenant_id, 
		       COALESCE(c.line_account_id::text, ''), COALESCE(la.name, ''),
		       COALESCE(COALESCE(c.whatsapp_account_id, c.wasender_account_id)::text, ''), 
		       COALESCE(COALESCE(wa.name, ws.name), ''),
		       COALESCE(c.tiktok_shop_account_id::text, ''), COALESCE(ts.name, ''),
		       COALESCE(c.facebook_page_id::text, ''), COALESCE(fp.page_name, ''),
		       COALESCE(c.instagram_account_id::text, ''), COALESCE(ig.name, ''),
		       COALESCE(c.telegram_account_id::text, ''), COALESCE(tg.name, ''),
		       COALESCE(c.platform, CASE 
		           WHEN c.line_account_id IS NOT NULL THEN 'line' 
		           WHEN c.wasender_account_id IS NOT NULL THEN 'wasender' 
		           WHEN c.tiktok_shop_account_id IS NOT NULL THEN 'tiktokshop'
		           WHEN c.facebook_page_id IS NOT NULL THEN 'facebook'
		           WHEN c.instagram_account_id IS NOT NULL THEN 'instagram'
		           WHEN c.telegram_account_id IS NOT NULL THEN 'telegram'
		           ELSE 'whatsapp' END) as platform,
		       c.customer_id, c.customer_name, COALESCE(c.custom_name, ''),
		       COALESCE(c.customer_avatar, ''), COALESCE(c.last_message, ''), 
		       COALESCE(c.last_message_at, c.created_at), c.unread_count, c.status,
		       COALESCE(c.bot_enabled, false),
		       COALESCE(c.ai_auto_reply_enabled, false),
		       c.created_at, c.updated_at
		FROM conversations c
		LEFT JOIN line_accounts la ON c.line_account_id = la.id
		LEFT JOIN whatsapp_accounts wa ON c.whatsapp_account_id = wa.id
		LEFT JOIN wasender_accounts ws ON c.wasender_account_id = ws.id
		LEFT JOIN tiktokshop_accounts ts ON c.tiktok_shop_account_id = ts.id
		LEFT JOIN facebook_pages fp ON c.facebook_page_id = fp.id
		LEFT JOIN instagram_accounts ig ON c.instagram_account_id = ig.id
		LEFT JOIN telegram_accounts tg ON c.telegram_account_id = tg.id
		WHERE c.id = $1 AND c.tenant_id = $2
	`

	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&conv.ID, &conv.TenantID,
		&conv.LineAccountID, &conv.LineAccountName,
		&conv.WhatsAppAccountID, &conv.WhatsAppAccountName,
		&conv.TikTokShopAccountID, &conv.TikTokShopAccountName,
		&conv.FacebookPageID, &conv.FacebookPageName,
		&conv.InstagramAccountID, &conv.InstagramAccountName,
		&conv.TelegramAccountID, &conv.TelegramAccountName,
		&conv.Platform,
		&conv.CustomerID, &conv.CustomerName, &conv.CustomName, &conv.CustomerAvatar,
		&conv.LastMessage, &conv.LastMessageAt, &conv.UnreadCount,
		&conv.Status, &conv.BotEnabled, &conv.AIAutoReplyEnabled,
		&conv.CreatedAt, &conv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return conv, nil
}

func (r *Repository) UpdateStatus(id, status string) error {
	query := `UPDATE conversations SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.DB.Exec(query, status, time.Now(), id)
	return err
}

func (r *Repository) MarkAsRead(tenantID, id string) error {
	query := `UPDATE conversations SET unread_count = 0, updated_at = $1 WHERE id = $2 AND tenant_id = $3`
	_, err := r.db.DB.Exec(query, time.Now(), id, tenantID)
	return err
}

func (r *Repository) UpdateCustomName(tenantID, id, customName string) error {
	query := `UPDATE conversations SET custom_name = $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, customName, time.Now(), id, tenantID)
	return err
}

func (r *Repository) UpdateBotEnabled(tenantID, id string, enabled bool) error {
	query := `UPDATE conversations SET bot_enabled = $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, enabled, time.Now(), id, tenantID)
	return err
}

func (r *Repository) GetBotEnabled(conversationID string) (bool, string, error) {
	var botEnabled bool
	var tenantID string
	err := r.db.DB.QueryRow(`SELECT COALESCE(bot_enabled, false), tenant_id FROM conversations WHERE id = $1`, conversationID).Scan(&botEnabled, &tenantID)
	if err != nil {
		return false, "", err
	}
	return botEnabled, tenantID, nil
}

func (r *Repository) GetTagsForConversations(conversationIDs []string) (map[string][]ConversationTag, error) {
	if len(conversationIDs) == 0 {
		return make(map[string][]ConversationTag), nil
	}

	query := `
		SELECT ct.conversation_id, t.id, t.name, t.color
		FROM conversation_tags ct
		JOIN tags t ON ct.tag_id = t.id
		WHERE ct.conversation_id = ANY($1)
		ORDER BY t.name ASC
	`

	rows, err := r.db.DB.Query(query, pq.Array(conversationIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string][]ConversationTag)
	for rows.Next() {
		var conversationID string
		var tag ConversationTag
		if err := rows.Scan(&conversationID, &tag.ID, &tag.Name, &tag.Color); err != nil {
			return nil, err
		}
		result[conversationID] = append(result[conversationID], tag)
	}

	return result, nil
}
