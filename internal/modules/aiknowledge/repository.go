package aiknowledge

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type AIKnowledgeFile struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	FileName  string    `json:"fileName"`
	FileURL   string    `json:"fileUrl"`
	FileType  string    `json:"fileType"`
	FileSize  int64     `json:"fileSize"`
	Content   string    `json:"content"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(tenantID string) ([]*AIKnowledgeFile, error) {
	query := `
		SELECT id, tenant_id, file_name, COALESCE(file_url, ''), file_type, file_size,
		       content, is_active, created_at, updated_at
		FROM ai_knowledge_files
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*AIKnowledgeFile
	for rows.Next() {
		item := &AIKnowledgeFile{}
		if err := rows.Scan(
			&item.ID, &item.TenantID, &item.FileName, &item.FileURL,
			&item.FileType, &item.FileSize, &item.Content,
			&item.IsActive, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) GetByID(tenantID, id string) (*AIKnowledgeFile, error) {
	query := `
		SELECT id, tenant_id, file_name, COALESCE(file_url, ''), file_type, file_size,
		       content, is_active, created_at, updated_at
		FROM ai_knowledge_files
		WHERE id = $1 AND tenant_id = $2
	`

	item := &AIKnowledgeFile{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&item.ID, &item.TenantID, &item.FileName, &item.FileURL,
		&item.FileType, &item.FileSize, &item.Content,
		&item.IsActive, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *Repository) Create(item *AIKnowledgeFile) error {
	query := `
		INSERT INTO ai_knowledge_files (tenant_id, file_name, file_url, file_type, file_size, content, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	now := time.Now()
	return r.db.DB.QueryRow(query,
		item.TenantID, item.FileName, item.FileURL, item.FileType,
		item.FileSize, item.Content, item.IsActive, now, now,
	).Scan(&item.ID)
}

func (r *Repository) UpdateContent(tenantID, id, content string) error {
	query := `UPDATE ai_knowledge_files SET content = $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, content, time.Now(), id, tenantID)
	return err
}

func (r *Repository) ToggleActive(tenantID, id string, isActive bool) error {
	query := `UPDATE ai_knowledge_files SET is_active = $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, isActive, time.Now(), id, tenantID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM ai_knowledge_files WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) ListActive(tenantID string) ([]*AIKnowledgeFile, error) {
	query := `
		SELECT id, tenant_id, file_name, COALESCE(file_url, ''), file_type, file_size,
		       content, is_active, created_at, updated_at
		FROM ai_knowledge_files
		WHERE tenant_id = $1 AND is_active = true
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*AIKnowledgeFile
	for rows.Next() {
		item := &AIKnowledgeFile{}
		if err := rows.Scan(
			&item.ID, &item.TenantID, &item.FileName, &item.FileURL,
			&item.FileType, &item.FileSize, &item.Content,
			&item.IsActive, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}
