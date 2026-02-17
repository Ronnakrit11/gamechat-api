package aisettings

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type AISettings struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenantId"`
	ChannelType  string    `json:"channelType"`
	ChannelID    string    `json:"channelId"`
	Enabled      bool      `json:"enabled"`
	SystemPrompt string    `json:"systemPrompt"`
	Model        string    `json:"model"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(tenantID string) ([]*AISettings, error) {
	query := `
		SELECT id, tenant_id, channel_type, channel_id, enabled, 
		       COALESCE(system_prompt, ''), COALESCE(model, 'gpt-4o-mini'),
		       created_at, updated_at
		FROM ai_settings
		WHERE tenant_id = $1
		ORDER BY channel_type, channel_id
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*AISettings
	for rows.Next() {
		item := &AISettings{}
		if err := rows.Scan(
			&item.ID, &item.TenantID, &item.ChannelType, &item.ChannelID,
			&item.Enabled, &item.SystemPrompt, &item.Model,
			&item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) GetByChannel(tenantID, channelType, channelID string) (*AISettings, error) {
	query := `
		SELECT id, tenant_id, channel_type, channel_id, enabled,
		       COALESCE(system_prompt, ''), COALESCE(model, 'gpt-4o-mini'),
		       created_at, updated_at
		FROM ai_settings
		WHERE tenant_id = $1 AND channel_type = $2 AND channel_id = $3
	`

	item := &AISettings{}
	err := r.db.DB.QueryRow(query, tenantID, channelType, channelID).Scan(
		&item.ID, &item.TenantID, &item.ChannelType, &item.ChannelID,
		&item.Enabled, &item.SystemPrompt, &item.Model,
		&item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *Repository) Upsert(item *AISettings) error {
	now := time.Now()
	query := `
		INSERT INTO ai_settings (tenant_id, channel_type, channel_id, enabled, system_prompt, model, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tenant_id, channel_type, channel_id)
		DO UPDATE SET enabled = $4, system_prompt = $5, model = $6, updated_at = $8
		RETURNING id
	`
	return r.db.DB.QueryRow(query,
		item.TenantID, item.ChannelType, item.ChannelID,
		item.Enabled, item.SystemPrompt, item.Model,
		now, now,
	).Scan(&item.ID)
}

func (r *Repository) GetAIAutoReplyEnabled(conversationID string) (bool, string, error) {
	var enabled bool
	var tenantID string
	err := r.db.DB.QueryRow(
		`SELECT COALESCE(ai_auto_reply_enabled, false), tenant_id FROM conversations WHERE id = $1`,
		conversationID,
	).Scan(&enabled, &tenantID)
	if err != nil {
		return false, "", err
	}
	return enabled, tenantID, nil
}

func (r *Repository) UpdateAIAutoReplyEnabled(tenantID, conversationID string, enabled bool) error {
	query := `UPDATE conversations SET ai_auto_reply_enabled = $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, enabled, time.Now(), conversationID, tenantID)
	return err
}
