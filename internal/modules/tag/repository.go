package tag

import (
	"fmt"
	"time"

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

// GetLineUserIDsAll returns every LINE conversation for a tenant, regardless of
// tag — used for the "send to everyone" broadcast option.
func (r *Repository) GetLineUserIDsAll(tenantID string) ([]BroadcastTarget, error) {
	query := `
		SELECT c.id, c.customer_id, c.line_account_id
		FROM conversations c
		WHERE c.tenant_id = $1 AND c.platform = 'line' AND c.line_account_id IS NOT NULL
	`

	rows, err := r.db.DB.Query(query, tenantID)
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

// ChannelBroadcastTarget is a platform-agnostic broadcast recipient, used for
// facebook/whatsapp/telegram broadcasts (LINE keeps its own GetLineUserIDsByTag).
type ChannelBroadcastTarget struct {
	ConversationID        string
	CustomerID            string
	CustomerName          string
	AccountID             string
	LastCustomerMessageAt *time.Time
}

// channelAccountColumn returns the conversations column that identifies the
// connected account for a given platform. whatsapp is backed by either the
// native Meta table or WAHA, so either column counts.
func channelAccountColumn(platform string) (string, error) {
	switch platform {
	case "facebook":
		return "c.facebook_page_id", nil
	case "whatsapp":
		return "COALESCE(c.whatsapp_account_id, c.waha_account_id)", nil
	case "telegram":
		return "c.telegram_account_id", nil
	default:
		return "", fmt.Errorf("unsupported broadcast platform: %s", platform)
	}
}

// GetBroadcastTargetsByTag returns tagged conversations for facebook/whatsapp/telegram,
// including the customer's last inbound message time so callers can enforce
// platform messaging-window policies (e.g. Facebook's 24-hour window).
func (r *Repository) GetBroadcastTargetsByTag(tagID, tenantID, platform string) ([]ChannelBroadcastTarget, error) {
	accountCol, err := channelAccountColumn(platform)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT c.id, c.customer_id, COALESCE(NULLIF(c.custom_name, ''), c.customer_name, ''), %s,
		       (SELECT MAX(m.created_at) FROM messages m WHERE m.conversation_id = c.id AND m.sender = 'customer')
		FROM conversations c
		JOIN conversation_tags ct ON c.id = ct.conversation_id
		WHERE ct.tag_id = $1 AND c.tenant_id = $2 AND c.platform = $3 AND %s IS NOT NULL
	`, accountCol, accountCol)

	rows, err := r.db.DB.Query(query, tagID, tenantID, platform)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []ChannelBroadcastTarget
	for rows.Next() {
		var t ChannelBroadcastTarget
		if err := rows.Scan(&t.ConversationID, &t.CustomerID, &t.CustomerName, &t.AccountID, &t.LastCustomerMessageAt); err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}

	return targets, nil
}

// GetBroadcastTargetsAll returns every facebook/whatsapp/telegram conversation for
// a tenant, regardless of tag — used for the "send to everyone" broadcast option.
func (r *Repository) GetBroadcastTargetsAll(tenantID, platform string) ([]ChannelBroadcastTarget, error) {
	accountCol, err := channelAccountColumn(platform)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT c.id, c.customer_id, COALESCE(NULLIF(c.custom_name, ''), c.customer_name, ''), %s,
		       (SELECT MAX(m.created_at) FROM messages m WHERE m.conversation_id = c.id AND m.sender = 'customer')
		FROM conversations c
		WHERE c.tenant_id = $1 AND c.platform = $2 AND %s IS NOT NULL
	`, accountCol, accountCol)

	rows, err := r.db.DB.Query(query, tenantID, platform)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []ChannelBroadcastTarget
	for rows.Next() {
		var t ChannelBroadcastTarget
		if err := rows.Scan(&t.ConversationID, &t.CustomerID, &t.CustomerName, &t.AccountID, &t.LastCustomerMessageAt); err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}

	return targets, nil
}
