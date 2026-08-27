package broadcast

import (
	"database/sql"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(h *BroadcastHistory) error {
	var lineAccountID interface{}
	if h.LineAccountID != "" {
		lineAccountID = h.LineAccountID
	}
	var tagID interface{}
	if h.TagID != "" {
		tagID = h.TagID
	}

	query := `
		INSERT INTO broadcast_history (id, tenant_id, line_account_id, channel_type, channel_id, channel_name, tag_id, message, message_type, flex_json, image_url, total_users, success_count, failed_count, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`
	_, err := r.db.DB.Exec(query,
		h.ID, h.TenantID, lineAccountID, h.ChannelType, h.ChannelID, h.ChannelName, tagID, h.Message, h.MessageType, h.FlexJSON, h.ImageURL,
		h.TotalUsers, h.SuccessCount, h.FailedCount, h.CreatedAt,
	)
	return err
}

func (r *Repository) ListByTenant(tenantID string, limit, offset int) ([]*BroadcastHistory, error) {
	query := `
		SELECT
			bh.id, bh.tenant_id, COALESCE(bh.line_account_id::text, ''), COALESCE(la.name, ''),
			bh.channel_type, COALESCE(bh.channel_id::text, ''), COALESCE(bh.channel_name, ''),
			COALESCE(bh.tag_id::text, ''),
			CASE WHEN bh.tag_id IS NULL THEN 'ทุกคน' ELSE COALESCE(t.name, 'Deleted') END,
			CASE WHEN bh.tag_id IS NULL THEN '#6b7280' ELSE COALESCE(t.color, '#888888') END,
			COALESCE(bh.message, ''), COALESCE(bh.message_type, 'text'), COALESCE(bh.flex_json, ''), COALESCE(bh.image_url, ''),
			bh.total_users, bh.success_count, bh.failed_count, bh.created_at
		FROM broadcast_history bh
		LEFT JOIN line_accounts la ON bh.line_account_id = la.id
		LEFT JOIN tags t ON bh.tag_id = t.id
		WHERE bh.tenant_id = $1
		ORDER BY bh.created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.DB.Query(query, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []*BroadcastHistory
	for rows.Next() {
		h := &BroadcastHistory{}
		if err := rows.Scan(
			&h.ID, &h.TenantID, &h.LineAccountID, &h.LineAccountName,
			&h.ChannelType, &h.ChannelID, &h.ChannelName,
			&h.TagID, &h.TagName, &h.TagColor,
			&h.Message, &h.MessageType, &h.FlexJSON, &h.ImageURL,
			&h.TotalUsers, &h.SuccessCount, &h.FailedCount, &h.CreatedAt,
		); err != nil {
			return nil, err
		}
		histories = append(histories, h)
	}

	return histories, nil
}

func (r *Repository) ListByLineAccount(tenantID, lineAccountID string, limit, offset int) ([]*BroadcastHistory, error) {
	query := `
		SELECT
			bh.id, bh.tenant_id, COALESCE(bh.line_account_id::text, ''), COALESCE(la.name, ''),
			bh.channel_type, COALESCE(bh.channel_id::text, ''), COALESCE(bh.channel_name, ''),
			COALESCE(bh.tag_id::text, ''),
			CASE WHEN bh.tag_id IS NULL THEN 'ทุกคน' ELSE COALESCE(t.name, 'Deleted') END,
			CASE WHEN bh.tag_id IS NULL THEN '#6b7280' ELSE COALESCE(t.color, '#888888') END,
			COALESCE(bh.message, ''), COALESCE(bh.message_type, 'text'), COALESCE(bh.flex_json, ''), COALESCE(bh.image_url, ''),
			bh.total_users, bh.success_count, bh.failed_count, bh.created_at
		FROM broadcast_history bh
		LEFT JOIN line_accounts la ON bh.line_account_id = la.id
		LEFT JOIN tags t ON bh.tag_id = t.id
		WHERE bh.tenant_id = $1 AND bh.line_account_id = $2
		ORDER BY bh.created_at DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.db.DB.Query(query, tenantID, lineAccountID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []*BroadcastHistory
	for rows.Next() {
		h := &BroadcastHistory{}
		if err := rows.Scan(
			&h.ID, &h.TenantID, &h.LineAccountID, &h.LineAccountName,
			&h.ChannelType, &h.ChannelID, &h.ChannelName,
			&h.TagID, &h.TagName, &h.TagColor,
			&h.Message, &h.MessageType, &h.FlexJSON, &h.ImageURL,
			&h.TotalUsers, &h.SuccessCount, &h.FailedCount, &h.CreatedAt,
		); err != nil {
			return nil, err
		}
		histories = append(histories, h)
	}

	return histories, nil
}

// ListByChannel returns broadcast history for a specific facebook/whatsapp/telegram account.
func (r *Repository) ListByChannel(tenantID, channelType, channelID string, limit, offset int) ([]*BroadcastHistory, error) {
	query := `
		SELECT
			bh.id, bh.tenant_id, COALESCE(bh.line_account_id::text, ''), COALESCE(la.name, ''),
			bh.channel_type, COALESCE(bh.channel_id::text, ''), COALESCE(bh.channel_name, ''),
			COALESCE(bh.tag_id::text, ''),
			CASE WHEN bh.tag_id IS NULL THEN 'ทุกคน' ELSE COALESCE(t.name, 'Deleted') END,
			CASE WHEN bh.tag_id IS NULL THEN '#6b7280' ELSE COALESCE(t.color, '#888888') END,
			COALESCE(bh.message, ''), COALESCE(bh.message_type, 'text'), COALESCE(bh.flex_json, ''), COALESCE(bh.image_url, ''),
			bh.total_users, bh.success_count, bh.failed_count, bh.created_at
		FROM broadcast_history bh
		LEFT JOIN line_accounts la ON bh.line_account_id = la.id
		LEFT JOIN tags t ON bh.tag_id = t.id
		WHERE bh.tenant_id = $1 AND bh.channel_type = $2 AND bh.channel_id = $3
		ORDER BY bh.created_at DESC
		LIMIT $4 OFFSET $5
	`
	rows, err := r.db.DB.Query(query, tenantID, channelType, channelID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []*BroadcastHistory
	for rows.Next() {
		h := &BroadcastHistory{}
		if err := rows.Scan(
			&h.ID, &h.TenantID, &h.LineAccountID, &h.LineAccountName,
			&h.ChannelType, &h.ChannelID, &h.ChannelName,
			&h.TagID, &h.TagName, &h.TagColor,
			&h.Message, &h.MessageType, &h.FlexJSON, &h.ImageURL,
			&h.TotalUsers, &h.SuccessCount, &h.FailedCount, &h.CreatedAt,
		); err != nil {
			return nil, err
		}
		histories = append(histories, h)
	}

	return histories, nil
}

func (r *Repository) CountByTenant(tenantID string) (int, error) {
	var count int
	err := r.db.DB.QueryRow("SELECT COUNT(*) FROM broadcast_history WHERE tenant_id = $1", tenantID).Scan(&count)
	return count, err
}

func (r *Repository) CountByLineAccount(tenantID, lineAccountID string) (int, error) {
	var count int
	err := r.db.DB.QueryRow("SELECT COUNT(*) FROM broadcast_history WHERE tenant_id = $1 AND line_account_id = $2", tenantID, lineAccountID).Scan(&count)
	return count, err
}

func (r *Repository) CountByChannel(tenantID, channelType, channelID string) (int, error) {
	var count int
	err := r.db.DB.QueryRow("SELECT COUNT(*) FROM broadcast_history WHERE tenant_id = $1 AND channel_type = $2 AND channel_id = $3", tenantID, channelType, channelID).Scan(&count)
	return count, err
}

// GetTotalSentByLineAccount returns the total messages sent via broadcast for a specific LINE account
func (r *Repository) GetTotalSentByLineAccount(tenantID, lineAccountID string) (int, error) {
	var total sql.NullInt64
	err := r.db.DB.QueryRow(`
		SELECT SUM(success_count) FROM broadcast_history
		WHERE tenant_id = $1 AND line_account_id = $2
	`, tenantID, lineAccountID).Scan(&total)
	if err != nil {
		return 0, err
	}
	if !total.Valid {
		return 0, nil
	}
	return int(total.Int64), nil
}
