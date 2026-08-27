package botdefaults

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

// BotDefault holds the default bot/AI toggle state applied to new
// conversations created for a specific connected channel account.
type BotDefault struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	ChannelType string    `json:"channelType"`
	ChannelID   string    `json:"channelId"`
	BotEnabled  bool      `json:"botEnabled"`
	AIEnabled   bool      `json:"aiEnabled"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(tenantID string) ([]*BotDefault, error) {
	query := `
		SELECT id, tenant_id, channel_type, channel_id, bot_enabled, ai_enabled, created_at, updated_at
		FROM bot_defaults
		WHERE tenant_id = $1
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*BotDefault
	for rows.Next() {
		item := &BotDefault{}
		if err := rows.Scan(
			&item.ID, &item.TenantID, &item.ChannelType, &item.ChannelID,
			&item.BotEnabled, &item.AIEnabled, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) GetByChannel(tenantID, channelType, channelID string) (*BotDefault, error) {
	item := &BotDefault{}
	err := r.db.DB.QueryRow(
		`SELECT id, tenant_id, channel_type, channel_id, bot_enabled, ai_enabled, created_at, updated_at
		 FROM bot_defaults WHERE tenant_id = $1 AND channel_type = $2 AND channel_id = $3`,
		tenantID, channelType, channelID,
	).Scan(&item.ID, &item.TenantID, &item.ChannelType, &item.ChannelID, &item.BotEnabled, &item.AIEnabled, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *Repository) Upsert(item *BotDefault) error {
	now := time.Now()
	query := `
		INSERT INTO bot_defaults (tenant_id, channel_type, channel_id, bot_enabled, ai_enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		ON CONFLICT (tenant_id, channel_type, channel_id)
		DO UPDATE SET bot_enabled = $4, ai_enabled = $5, updated_at = $6
		RETURNING id, created_at, updated_at
	`
	return r.db.DB.QueryRow(query,
		item.TenantID, item.ChannelType, item.ChannelID,
		item.BotEnabled, item.AIEnabled, now,
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

// ApplyToExisting overwrites bot_enabled/ai_auto_reply_enabled on every conversation
// already belonging to a channel account, so a default saved after those
// conversations existed can be applied retroactively rather than only affecting
// conversations created from then on. Returns the number of rows updated.
func (r *Repository) ApplyToExisting(tenantID, channelType, channelID string, botEnabled, aiEnabled bool) (int64, error) {
	var accountCond string
	switch channelType {
	case "line":
		accountCond = "c.line_account_id = $4"
	case "facebook":
		accountCond = "c.facebook_page_id = $4"
	case "whatsapp":
		accountCond = "(c.whatsapp_account_id = $4 OR c.waha_account_id = $4)"
	case "telegram":
		accountCond = "c.telegram_account_id = $4"
	default:
		return 0, fmt.Errorf("unsupported channel type: %s", channelType)
	}

	query := fmt.Sprintf(`
		UPDATE conversations c
		SET bot_enabled = $1, ai_auto_reply_enabled = $2, updated_at = NOW()
		WHERE c.tenant_id = $3 AND %s
	`, accountCond)

	result, err := r.db.DB.Exec(query, botEnabled, aiEnabled, tenantID, channelID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Lookup returns the configured default bot/AI toggle state for a channel
// account, applied when a brand-new conversation is created for it. It
// resolves to (false, false) whenever no default has been configured, so
// callers can always use the result unconditionally.
func Lookup(db *storage.Postgres, tenantID, channelType, channelID string) (botEnabled, aiEnabled bool) {
	if channelID == "" {
		return false, false
	}
	err := db.DB.QueryRow(
		`SELECT bot_enabled, ai_enabled FROM bot_defaults WHERE tenant_id = $1 AND channel_type = $2 AND channel_id = $3`,
		tenantID, channelType, channelID,
	).Scan(&botEnabled, &aiEnabled)
	if err != nil && err != sql.ErrNoRows {
		log.Printf("[BotDefaults] lookup failed for %s/%s: %v", channelType, channelID, err)
	}
	return botEnabled, aiEnabled
}
