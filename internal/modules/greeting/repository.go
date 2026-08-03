package greeting

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

// QuickReplies is a JSON-serializable string slice for DB storage
type QuickReplies []string

func (q QuickReplies) Value() (driver.Value, error) {
	if q == nil {
		return "[]", nil
	}
	b, err := json.Marshal(q)
	return string(b), err
}

func (q *QuickReplies) Scan(src interface{}) error {
	if src == nil {
		*q = QuickReplies{}
		return nil
	}
	var data []byte
	switch v := src.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		*q = QuickReplies{}
		return nil
	}
	return json.Unmarshal(data, q)
}

type GreetingMessage struct {
	ID               string       `json:"id"`
	TenantID         string       `json:"tenantId"`
	ChannelType      string       `json:"channelType"` // "line" | "facebook"
	LineAccountID    string       `json:"lineAccountId,omitempty"`
	LineAccountName  string       `json:"lineAccountName,omitempty"`
	FacebookPageID   string       `json:"facebookPageId,omitempty"`
	FacebookPageName string       `json:"facebookPageName,omitempty"`
	MessageText      string       `json:"messageText"`
	ImageURL         string       `json:"imageUrl,omitempty"`
	QuickReplies     QuickReplies `json:"quickReplies"`
	IsActive         bool         `json:"isActive"`
	CooldownMinutes  int          `json:"cooldownMinutes"`
	CreatedAt        time.Time    `json:"createdAt"`
	UpdatedAt        time.Time    `json:"updatedAt"`
}

// nullIfEmpty converts empty strings to nil for nullable UUID columns
func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(g *GreetingMessage) error {
	if g.ChannelType == "" {
		g.ChannelType = "line"
	}
	query := `
		INSERT INTO greeting_messages (id, tenant_id, channel_type, line_account_id, facebook_page_id, message_text, image_url, quick_replies, is_active, cooldown_minutes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.DB.Exec(query, g.ID, g.TenantID, g.ChannelType, nullIfEmpty(g.LineAccountID), nullIfEmpty(g.FacebookPageID), g.MessageText, g.ImageURL, g.QuickReplies, g.IsActive, g.CooldownMinutes)
	return err
}

const selectColumns = `
	SELECT g.id, g.tenant_id, COALESCE(g.channel_type, 'line'), COALESCE(g.line_account_id::text, ''), COALESCE(la.name, ''),
	       COALESCE(g.facebook_page_id::text, ''), COALESCE(fp.page_name, fp.name, ''), g.message_text, COALESCE(g.image_url, ''),
	       COALESCE(g.quick_replies, '[]'), g.is_active, g.cooldown_minutes, g.created_at, g.updated_at
	FROM greeting_messages g
	LEFT JOIN line_accounts la ON g.line_account_id = la.id
	LEFT JOIN facebook_pages fp ON g.facebook_page_id = fp.id
`

func scanGreeting(scan func(dest ...interface{}) error) (*GreetingMessage, error) {
	g := &GreetingMessage{}
	err := scan(&g.ID, &g.TenantID, &g.ChannelType, &g.LineAccountID, &g.LineAccountName,
		&g.FacebookPageID, &g.FacebookPageName, &g.MessageText, &g.ImageURL,
		&g.QuickReplies, &g.IsActive, &g.CooldownMinutes, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (r *Repository) List(tenantID string) ([]*GreetingMessage, error) {
	query := selectColumns + `
		WHERE g.tenant_id = $1
		ORDER BY g.created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*GreetingMessage
	for rows.Next() {
		g, err := scanGreeting(rows.Scan)
		if err != nil {
			return nil, err
		}
		items = append(items, g)
	}
	return items, nil
}

func (r *Repository) Get(tenantID, id string) (*GreetingMessage, error) {
	query := selectColumns + `
		WHERE g.id = $1 AND g.tenant_id = $2
	`
	return scanGreeting(r.db.DB.QueryRow(query, id, tenantID).Scan)
}

func (r *Repository) Update(g *GreetingMessage) error {
	if g.ChannelType == "" {
		g.ChannelType = "line"
	}
	query := `
		UPDATE greeting_messages SET channel_type = $1, line_account_id = $2, facebook_page_id = $3, message_text = $4, image_url = $5, quick_replies = $6, is_active = $7, cooldown_minutes = $8, updated_at = NOW()
		WHERE id = $9 AND tenant_id = $10
	`
	_, err := r.db.DB.Exec(query, g.ChannelType, nullIfEmpty(g.LineAccountID), nullIfEmpty(g.FacebookPageID), g.MessageText, g.ImageURL, g.QuickReplies, g.IsActive, g.CooldownMinutes, g.ID, g.TenantID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM greeting_messages WHERE id = $1 AND tenant_id = $2`, id, tenantID)
	return err
}

// GetActiveForLineAccount returns the active greeting message for a LINE account
func (r *Repository) GetActiveForLineAccount(lineAccountID string) (*GreetingMessage, error) {
	query := selectColumns + `
		WHERE g.line_account_id = $1 AND g.is_active = true
		ORDER BY g.created_at ASC LIMIT 1
	`
	return scanGreeting(r.db.DB.QueryRow(query, lineAccountID).Scan)
}

// GetActiveForFacebookPage returns the active greeting message for a Facebook page (internal id)
func (r *Repository) GetActiveForFacebookPage(facebookPageID string) (*GreetingMessage, error) {
	query := selectColumns + `
		WHERE g.facebook_page_id = $1 AND g.is_active = true
		ORDER BY g.created_at ASC LIMIT 1
	`
	return scanGreeting(r.db.DB.QueryRow(query, facebookPageID).Scan)
}

// GetActiveForChannel returns the active greeting for the given channel account
func (r *Repository) GetActiveForChannel(channelType, accountID string) (*GreetingMessage, error) {
	if channelType == "facebook" {
		return r.GetActiveForFacebookPage(accountID)
	}
	return r.GetActiveForLineAccount(accountID)
}
