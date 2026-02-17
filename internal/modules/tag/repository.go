package tag

import (
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(tenantID string) ([]*Tag, error) {
	query := `
		SELECT id, tenant_id, name, color, created_at, updated_at
		FROM tags
		WHERE tenant_id = $1
		ORDER BY name ASC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []*Tag
	for rows.Next() {
		tag := &Tag{}
		if err := rows.Scan(&tag.ID, &tag.TenantID, &tag.Name, &tag.Color, &tag.CreatedAt, &tag.UpdatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

func (r *Repository) GetByID(id, tenantID string) (*Tag, error) {
	query := `
		SELECT id, tenant_id, name, color, created_at, updated_at
		FROM tags
		WHERE id = $1 AND tenant_id = $2
	`

	tag := &Tag{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&tag.ID, &tag.TenantID, &tag.Name, &tag.Color, &tag.CreatedAt, &tag.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return tag, nil
}

func (r *Repository) Create(tag *Tag) error {
	query := `
		INSERT INTO tags (tenant_id, name, color)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	return r.db.DB.QueryRow(query, tag.TenantID, tag.Name, tag.Color).Scan(
		&tag.ID, &tag.CreatedAt, &tag.UpdatedAt,
	)
}

func (r *Repository) Update(tag *Tag) error {
	query := `
		UPDATE tags
		SET name = $1, color = $2, updated_at = NOW()
		WHERE id = $3 AND tenant_id = $4
		RETURNING updated_at
	`

	return r.db.DB.QueryRow(query, tag.Name, tag.Color, tag.ID, tag.TenantID).Scan(&tag.UpdatedAt)
}

func (r *Repository) Delete(id, tenantID string) error {
	query := `DELETE FROM tags WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) GetTagsByConversation(conversationID string) ([]*Tag, error) {
	query := `
		SELECT t.id, t.tenant_id, t.name, t.color, t.created_at, t.updated_at
		FROM tags t
		JOIN conversation_tags ct ON t.id = ct.tag_id
		WHERE ct.conversation_id = $1
		ORDER BY t.name ASC
	`

	rows, err := r.db.DB.Query(query, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []*Tag
	for rows.Next() {
		tag := &Tag{}
		if err := rows.Scan(&tag.ID, &tag.TenantID, &tag.Name, &tag.Color, &tag.CreatedAt, &tag.UpdatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

func (r *Repository) AddTagToConversation(conversationID, tagID string) error {
	query := `
		INSERT INTO conversation_tags (conversation_id, tag_id)
		VALUES ($1, $2)
		ON CONFLICT (conversation_id, tag_id) DO NOTHING
	`
	_, err := r.db.DB.Exec(query, conversationID, tagID)
	return err
}

func (r *Repository) RemoveTagFromConversation(conversationID, tagID string) error {
	query := `DELETE FROM conversation_tags WHERE conversation_id = $1 AND tag_id = $2`
	_, err := r.db.DB.Exec(query, conversationID, tagID)
	return err
}

func (r *Repository) GetConversationsByTag(tagID, tenantID string) ([]string, error) {
	query := `
		SELECT c.customer_id
		FROM conversations c
		JOIN conversation_tags ct ON c.id = ct.conversation_id
		WHERE ct.tag_id = $1 AND c.tenant_id = $2
	`

	rows, err := r.db.DB.Query(query, tagID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customerIDs []string
	for rows.Next() {
		var customerID string
		if err := rows.Scan(&customerID); err != nil {
			return nil, err
		}
		customerIDs = append(customerIDs, customerID)
	}

	return customerIDs, nil
}

type BroadcastTarget struct {
	ConversationID string
	LineUserID     string
	LineAccountID  string
}

func (r *Repository) GetLineUserIDsByTag(tagID, tenantID string) ([]BroadcastTarget, error) {
	query := `
		SELECT c.id, c.customer_id, c.line_account_id
		FROM conversations c
		JOIN conversation_tags ct ON c.id = ct.conversation_id
		WHERE ct.tag_id = $1 AND c.tenant_id = $2 AND c.platform = 'line' AND c.line_account_id IS NOT NULL
	`

	rows, err := r.db.DB.Query(query, tagID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []BroadcastTarget
	for rows.Next() {
		var user BroadcastTarget
		if err := rows.Scan(&user.ConversationID, &user.LineUserID, &user.LineAccountID); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}
