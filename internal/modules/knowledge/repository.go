package knowledge

import (
	"time"

	"github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type KnowledgeItem struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenantId"`
	ChannelID      string    `json:"channelId"`
	ChannelType    string    `json:"channelType"`
	Title          string    `json:"title"`
	Keywords       []string  `json:"keywords"`
	AnswerText     string    `json:"answerText"`
	AnswerImageURL string    `json:"answerImageUrl,omitempty"`
	IsActive       bool      `json:"isActive"`
	SortOrder      int       `json:"sortOrder"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(tenantID string) ([]*KnowledgeItem, error) {
	query := `
		SELECT id, tenant_id, COALESCE(channel_id, ''), COALESCE(channel_type, ''),
		       title, keywords, answer_text, COALESCE(answer_image_url, ''),
		       is_active, sort_order, created_at, updated_at
		FROM bot_knowledge
		WHERE tenant_id = $1
		ORDER BY sort_order ASC, created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*KnowledgeItem
	for rows.Next() {
		item := &KnowledgeItem{}
		if err := rows.Scan(
			&item.ID, &item.TenantID, &item.ChannelID, &item.ChannelType,
			&item.Title, pq.Array(&item.Keywords),
			&item.AnswerText, &item.AnswerImageURL,
			&item.IsActive, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) GetByID(tenantID, id string) (*KnowledgeItem, error) {
	query := `
		SELECT id, tenant_id, COALESCE(channel_id, ''), COALESCE(channel_type, ''),
		       title, keywords, answer_text, COALESCE(answer_image_url, ''),
		       is_active, sort_order, created_at, updated_at
		FROM bot_knowledge
		WHERE id = $1 AND tenant_id = $2
	`

	item := &KnowledgeItem{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&item.ID, &item.TenantID, &item.ChannelID, &item.ChannelType,
		&item.Title, pq.Array(&item.Keywords),
		&item.AnswerText, &item.AnswerImageURL,
		&item.IsActive, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *Repository) Create(item *KnowledgeItem) error {
	query := `
		INSERT INTO bot_knowledge (tenant_id, channel_id, channel_type, title, keywords, answer_text, answer_image_url, is_active, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`
	now := time.Now()
	return r.db.DB.QueryRow(query,
		item.TenantID, item.ChannelID, item.ChannelType,
		item.Title, pq.Array(item.Keywords),
		item.AnswerText, nilIfEmpty(item.AnswerImageURL),
		item.IsActive, item.SortOrder, now, now,
	).Scan(&item.ID)
}

func (r *Repository) Update(item *KnowledgeItem) error {
	query := `
		UPDATE bot_knowledge
		SET title = $1, keywords = $2, answer_text = $3, answer_image_url = $4,
		    is_active = $5, sort_order = $6, updated_at = $7,
		    channel_id = $8, channel_type = $9
		WHERE id = $10 AND tenant_id = $11
	`
	_, err := r.db.DB.Exec(query,
		item.Title, pq.Array(item.Keywords),
		item.AnswerText, nilIfEmpty(item.AnswerImageURL),
		item.IsActive, item.SortOrder, time.Now(),
		item.ChannelID, item.ChannelType,
		item.ID, item.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM bot_knowledge WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) ListActive(tenantID string) ([]*KnowledgeItem, error) {
	query := `
		SELECT id, tenant_id, COALESCE(channel_id, ''), COALESCE(channel_type, ''),
		       title, keywords, answer_text, COALESCE(answer_image_url, ''),
		       is_active, sort_order, created_at, updated_at
		FROM bot_knowledge
		WHERE tenant_id = $1 AND is_active = true
		ORDER BY sort_order ASC, created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*KnowledgeItem
	for rows.Next() {
		item := &KnowledgeItem{}
		if err := rows.Scan(
			&item.ID, &item.TenantID, &item.ChannelID, &item.ChannelType,
			&item.Title, pq.Array(&item.Keywords),
			&item.AnswerText, &item.AnswerImageURL,
			&item.IsActive, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func nilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
