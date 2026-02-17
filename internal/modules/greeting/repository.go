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
	ID              string       `json:"id"`
	TenantID        string       `json:"tenantId"`
	LineAccountID   string       `json:"lineAccountId"`
	LineAccountName string       `json:"lineAccountName,omitempty"`
	MessageText     string       `json:"messageText"`
	ImageURL        string       `json:"imageUrl,omitempty"`
	QuickReplies    QuickReplies `json:"quickReplies"`
	IsActive        bool         `json:"isActive"`
	CooldownMinutes int          `json:"cooldownMinutes"`
	CreatedAt       time.Time    `json:"createdAt"`
	UpdatedAt       time.Time    `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(g *GreetingMessage) error {
	query := `
		INSERT INTO greeting_messages (id, tenant_id, line_account_id, message_text, image_url, quick_replies, is_active, cooldown_minutes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.DB.Exec(query, g.ID, g.TenantID, g.LineAccountID, g.MessageText, g.ImageURL, g.QuickReplies, g.IsActive, g.CooldownMinutes)
	return err
}

func (r *Repository) List(tenantID string) ([]*GreetingMessage, error) {
	query := `
		SELECT g.id, g.tenant_id, g.line_account_id, COALESCE(la.name, ''), g.message_text, COALESCE(g.image_url, ''),
		       COALESCE(g.quick_replies, '[]'), g.is_active, g.cooldown_minutes, g.created_at, g.updated_at
		FROM greeting_messages g
		LEFT JOIN line_accounts la ON g.line_account_id = la.id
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
		g := &GreetingMessage{}
		if err := rows.Scan(&g.ID, &g.TenantID, &g.LineAccountID, &g.LineAccountName, &g.MessageText, &g.ImageURL,
			&g.QuickReplies, &g.IsActive, &g.CooldownMinutes, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, g)
	}
	return items, nil
}

func (r *Repository) Get(tenantID, id string) (*GreetingMessage, error) {
	query := `
		SELECT g.id, g.tenant_id, g.line_account_id, COALESCE(la.name, ''), g.message_text, COALESCE(g.image_url, ''),
		       COALESCE(g.quick_replies, '[]'), g.is_active, g.cooldown_minutes, g.created_at, g.updated_at
		FROM greeting_messages g
		LEFT JOIN line_accounts la ON g.line_account_id = la.id
		WHERE g.id = $1 AND g.tenant_id = $2
	`
	g := &GreetingMessage{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(&g.ID, &g.TenantID, &g.LineAccountID, &g.LineAccountName, &g.MessageText, &g.ImageURL,
		&g.QuickReplies, &g.IsActive, &g.CooldownMinutes, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (r *Repository) Update(g *GreetingMessage) error {
	query := `
		UPDATE greeting_messages SET line_account_id = $1, message_text = $2, image_url = $3, quick_replies = $4, is_active = $5, cooldown_minutes = $6, updated_at = NOW()
		WHERE id = $7 AND tenant_id = $8
	`
	_, err := r.db.DB.Exec(query, g.LineAccountID, g.MessageText, g.ImageURL, g.QuickReplies, g.IsActive, g.CooldownMinutes, g.ID, g.TenantID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM greeting_messages WHERE id = $1 AND tenant_id = $2`, id, tenantID)
	return err
}

// GetActiveForLineAccount returns the active greeting message for a LINE account
func (r *Repository) GetActiveForLineAccount(lineAccountID string) (*GreetingMessage, error) {
	query := `
		SELECT id, tenant_id, line_account_id, '', message_text, COALESCE(image_url, ''),
		       COALESCE(quick_replies, '[]'), is_active, cooldown_minutes, created_at, updated_at
		FROM greeting_messages
		WHERE line_account_id = $1 AND is_active = true
		ORDER BY created_at ASC LIMIT 1
	`
	g := &GreetingMessage{}
	err := r.db.DB.QueryRow(query, lineAccountID).Scan(&g.ID, &g.TenantID, &g.LineAccountID, &g.LineAccountName, &g.MessageText, &g.ImageURL,
		&g.QuickReplies, &g.IsActive, &g.CooldownMinutes, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}
