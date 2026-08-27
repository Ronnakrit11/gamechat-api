package facebook

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/modules/botdefaults"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type FacebookPage struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	UserID          string    `json:"userId"`
	Name            string    `json:"name"`
	PageID          string    `json:"pageId"`
	PageName        string    `json:"pageName"`
	PageAccessToken string    `json:"-"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type Conversation struct {
	ID             string
	TenantID       string
	FacebookPageID string
	CustomerID     string
	CustomerName   string
	Platform       string
	Status         string
	LastMessage    string
	LastMessageAt  time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(page *FacebookPage) error {
	query := `
		INSERT INTO facebook_pages (tenant_id, user_id, name, page_id, page_name, page_access_token, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	return r.db.DB.QueryRow(query,
		page.TenantID,
		page.UserID,
		page.Name,
		page.PageID,
		page.PageName,
		page.PageAccessToken,
		page.Status,
	).Scan(&page.ID, &page.CreatedAt, &page.UpdatedAt)
}

func (r *Repository) List(tenantID string) ([]*FacebookPage, error) {
	return r.ListByUserID(tenantID)
}

func (r *Repository) ListByUserID(userID string) ([]*FacebookPage, error) {
	query := `
		SELECT id, tenant_id, COALESCE(user_id::text, ''), name, page_id, page_name, status, created_at, updated_at
		FROM facebook_pages
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []*FacebookPage
	for rows.Next() {
		page := &FacebookPage{}
		err := rows.Scan(
			&page.ID,
			&page.TenantID,
			&page.UserID,
			&page.Name,
			&page.PageID,
			&page.PageName,
			&page.Status,
			&page.CreatedAt,
			&page.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}

	return pages, nil
}

func (r *Repository) GetByID(id string) (*FacebookPage, error) {
	query := `
		SELECT id, tenant_id, name, page_id, page_name, status, created_at, updated_at
		FROM facebook_pages
		WHERE id = $1
	`

	page := &FacebookPage{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&page.ID,
		&page.TenantID,
		&page.Name,
		&page.PageID,
		&page.PageName,
		&page.Status,
		&page.CreatedAt,
		&page.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return page, nil
}

func (r *Repository) GetByIDWithToken(id string) (*FacebookPage, error) {
	query := `
		SELECT id, tenant_id, name, page_id, page_name, page_access_token, status, created_at, updated_at
		FROM facebook_pages
		WHERE id = $1
	`

	page := &FacebookPage{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&page.ID,
		&page.TenantID,
		&page.Name,
		&page.PageID,
		&page.PageName,
		&page.PageAccessToken,
		&page.Status,
		&page.CreatedAt,
		&page.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return page, nil
}

func (r *Repository) GetByPageID(pageID string) (*FacebookPage, error) {
	query := `
		SELECT id, tenant_id, name, page_id, page_name, page_access_token, status, created_at, updated_at
		FROM facebook_pages
		WHERE page_id = $1
	`

	page := &FacebookPage{}
	err := r.db.DB.QueryRow(query, pageID).Scan(
		&page.ID,
		&page.TenantID,
		&page.Name,
		&page.PageID,
		&page.PageName,
		&page.PageAccessToken,
		&page.Status,
		&page.CreatedAt,
		&page.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return page, nil
}

func (r *Repository) Update(page *FacebookPage) error {
	query := `
		UPDATE facebook_pages
		SET name = $1, page_name = $2, status = $3, updated_at = NOW()
		WHERE id = $4
	`

	_, err := r.db.DB.Exec(query, page.Name, page.PageName, page.Status, page.ID)
	return err
}

func (r *Repository) UpdateToken(id, token string) error {
	query := `
		UPDATE facebook_pages
		SET page_access_token = $1, updated_at = NOW()
		WHERE id = $2
	`

	_, err := r.db.DB.Exec(query, token, id)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM facebook_pages WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

// GetPersistentMenu returns the stored persistent menu config + enabled flag for a page.
// Returns ("", false, nil) when no menu is stored.
func (r *Repository) GetPersistentMenu(id string) (menuJSON string, enabled bool, err error) {
	query := `SELECT COALESCE(persistent_menu::text, ''), COALESCE(persistent_menu_enabled, false) FROM facebook_pages WHERE id = $1`
	err = r.db.DB.QueryRow(query, id).Scan(&menuJSON, &enabled)
	return
}

// SetPersistentMenu stores the persistent menu JSONB config and enabled flag.
func (r *Repository) SetPersistentMenu(id, menuJSON string, enabled bool) error {
	query := `UPDATE facebook_pages SET persistent_menu = $1::jsonb, persistent_menu_enabled = $2, updated_at = NOW() WHERE id = $3`
	_, err := r.db.DB.Exec(query, menuJSON, enabled, id)
	return err
}

func (r *Repository) GetOrCreateConversation(facebookPageID, customerID, customerName, tenantID string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, facebook_page_id, customer_id, customer_name, platform, status, last_message, last_message_at, created_at, updated_at
		FROM conversations
		WHERE facebook_page_id = $1 AND customer_id = $2
	`

	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, facebookPageID, customerID).Scan(
		&conv.ID,
		&conv.TenantID,
		&conv.FacebookPageID,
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
		botEnabled, aiEnabled := botdefaults.Lookup(r.db, tenantID, "facebook", facebookPageID)

		insertQuery := `
			INSERT INTO conversations (id, tenant_id, facebook_page_id, customer_id, customer_name, platform, status, last_message, last_message_at, bot_enabled, ai_auto_reply_enabled)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, 'facebook', 'open', '', NOW(), $5, $6)
			RETURNING id, tenant_id, facebook_page_id, customer_id, customer_name, platform, status, last_message, last_message_at, created_at, updated_at
		`

		err = r.db.DB.QueryRow(insertQuery, tenantID, facebookPageID, customerID, customerName, botEnabled, aiEnabled).Scan(
			&conv.ID,
			&conv.TenantID,
			&conv.FacebookPageID,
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
		// Update customer name if we got a real name (not PSID) and it's different
		updateQuery := `UPDATE conversations SET customer_name = $1, updated_at = NOW() WHERE id = $2`
		r.db.DB.Exec(updateQuery, customerName, conv.ID)
		conv.CustomerName = customerName
	}

	return conv, nil
}

func (r *Repository) GetOrCreateConversationWithAvatar(facebookPageID, customerID, customerName, customerAvatar, tenantID string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, facebook_page_id, customer_id, customer_name, COALESCE(customer_avatar, ''), platform, status, last_message, last_message_at, created_at, updated_at
		FROM conversations
		WHERE facebook_page_id = $1 AND customer_id = $2
	`

	conv := &Conversation{}
	var avatar string
	err := r.db.DB.QueryRow(query, facebookPageID, customerID).Scan(
		&conv.ID,
		&conv.TenantID,
		&conv.FacebookPageID,
		&conv.CustomerID,
		&conv.CustomerName,
		&avatar,
		&conv.Platform,
		&conv.Status,
		&conv.LastMessage,
		&conv.LastMessageAt,
		&conv.CreatedAt,
		&conv.UpdatedAt,
	)

	if err != nil {
		// Create new conversation with avatar
		botEnabled, aiEnabled := botdefaults.Lookup(r.db, tenantID, "facebook", facebookPageID)

		insertQuery := `
			INSERT INTO conversations (id, tenant_id, facebook_page_id, customer_id, customer_name, customer_avatar, platform, status, last_message, last_message_at, bot_enabled, ai_auto_reply_enabled)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, 'facebook', 'open', '', NOW(), $6, $7)
			RETURNING id, tenant_id, facebook_page_id, customer_id, customer_name, platform, status, last_message, last_message_at, created_at, updated_at
		`

		err = r.db.DB.QueryRow(insertQuery, tenantID, facebookPageID, customerID, customerName, customerAvatar, botEnabled, aiEnabled).Scan(
			&conv.ID,
			&conv.TenantID,
			&conv.FacebookPageID,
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
	} else {
		// Update name and avatar if changed
		needsUpdate := false
		if customerName != customerID && conv.CustomerName != customerName {
			conv.CustomerName = customerName
			needsUpdate = true
		}
		if customerAvatar != "" && avatar != customerAvatar {
			needsUpdate = true
		}
		if needsUpdate {
			updateQuery := `UPDATE conversations SET customer_name = $1, customer_avatar = $2, updated_at = NOW() WHERE id = $3`
			r.db.DB.Exec(updateQuery, customerName, customerAvatar, conv.ID)
		}
	}

	return conv, nil
}

func (r *Repository) UpdateConversationLastMessage(conversationID, message string) error {
	query := `
		UPDATE conversations
		SET last_message = $1, last_message_at = NOW(), updated_at = NOW()
		WHERE id = $2
	`

	_, err := r.db.DB.Exec(query, message, conversationID)
	return err
}

func (r *Repository) GetConversationByID(conversationID string) (*Conversation, error) {
	query := `
		SELECT id, tenant_id, COALESCE(facebook_page_id::text, ''), customer_id, COALESCE(customer_name, ''), COALESCE(platform, ''), status, COALESCE(last_message, ''), COALESCE(last_message_at, created_at), created_at, updated_at
		FROM conversations
		WHERE id = $1
	`

	conv := &Conversation{}
	err := r.db.DB.QueryRow(query, conversationID).Scan(
		&conv.ID,
		&conv.TenantID,
		&conv.FacebookPageID,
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

	return conv, nil
}
