package followup

import (
	"database/sql"
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type FollowUpFlow struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenantId"`
	ChannelType         string    `json:"channelType"` // "line" | "whatsapp" | "telegram"
	LineAccountID       string    `json:"lineAccountId,omitempty"`
	LineAccountName     string    `json:"lineAccountName,omitempty"`
	WhatsappAccountID   string    `json:"whatsappAccountId,omitempty"`
	WhatsappAccountName string    `json:"whatsappAccountName,omitempty"`
	WahaAccountID       string    `json:"wahaAccountId,omitempty"`
	WahaAccountName     string    `json:"wahaAccountName,omitempty"`
	TelegramAccountID   string    `json:"telegramAccountId,omitempty"`
	TelegramAccountName string    `json:"telegramAccountName,omitempty"`
	Name                string    `json:"name"`
	MessageText         string    `json:"messageText"`
	ImageURL            string    `json:"imageUrl,omitempty"`
	MaxPushes           int       `json:"maxPushes"`
	IntervalMinutes     int       `json:"intervalMinutes"`
	AllowedStartHour    int       `json:"allowedStartHour"`
	AllowedEndHour      int       `json:"allowedEndHour"`
	IsActive            bool      `json:"isActive"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type ConversationFollowUp struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversationId"`
	FlowID         string     `json:"flowId"`
	PaymentStatus  string     `json:"paymentStatus"`
	PushCount      int        `json:"pushCount"`
	LastPushedAt   *time.Time `json:"lastPushedAt,omitempty"`
	IsActive       bool       `json:"isActive"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

type PendingPush struct {
	FollowUpID        string
	ConversationID    string
	FlowID            string
	ChannelType       string
	LineAccountID     string
	WhatsappAccountID string
	WahaAccountID     string
	TelegramAccountID string
	CustomerID        string
	ChatID            sql.NullInt64
	MessageText       string
	ImageURL          string
	PushCount         int
	MaxPushes         int
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// nullIfEmpty converts empty strings to nil for nullable UUID columns
func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// --- Flow CRUD ---

func (r *Repository) CreateFlow(flow *FollowUpFlow) error {
	if flow.ChannelType == "" {
		flow.ChannelType = "line"
	}
	query := `
		INSERT INTO follow_up_flows (id, tenant_id, channel_type, line_account_id, whatsapp_account_id, waha_account_id, telegram_account_id, name, message_text, image_url, max_pushes, interval_minutes, allowed_start_hour, allowed_end_hour, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`
	_, err := r.db.DB.Exec(query, flow.ID, flow.TenantID, flow.ChannelType, nullIfEmpty(flow.LineAccountID), nullIfEmpty(flow.WhatsappAccountID), nullIfEmpty(flow.WahaAccountID), nullIfEmpty(flow.TelegramAccountID), flow.Name, flow.MessageText, flow.ImageURL, flow.MaxPushes, flow.IntervalMinutes, flow.AllowedStartHour, flow.AllowedEndHour, flow.IsActive)
	return err
}

const flowSelectColumns = `
	SELECT f.id, f.tenant_id, COALESCE(f.channel_type, 'line'),
	       COALESCE(f.line_account_id::text, ''), COALESCE(la.name, ''),
	       COALESCE(f.whatsapp_account_id::text, ''), COALESCE(wa.name, ''),
	       COALESCE(f.waha_account_id::text, ''), COALESCE(wh.name, ''),
	       COALESCE(f.telegram_account_id::text, ''), COALESCE(tg.name, ''),
	       f.name, f.message_text, COALESCE(f.image_url, ''),
	       f.max_pushes, f.interval_minutes, f.allowed_start_hour, f.allowed_end_hour, f.is_active, f.created_at, f.updated_at
	FROM follow_up_flows f
	LEFT JOIN line_accounts la ON f.line_account_id = la.id
	LEFT JOIN whatsapp_accounts wa ON f.whatsapp_account_id = wa.id
	LEFT JOIN waha_accounts wh ON f.waha_account_id = wh.id
	LEFT JOIN telegram_accounts tg ON f.telegram_account_id = tg.id
`

func scanFlow(scan func(dest ...interface{}) error) (*FollowUpFlow, error) {
	f := &FollowUpFlow{}
	err := scan(&f.ID, &f.TenantID, &f.ChannelType,
		&f.LineAccountID, &f.LineAccountName,
		&f.WhatsappAccountID, &f.WhatsappAccountName,
		&f.WahaAccountID, &f.WahaAccountName,
		&f.TelegramAccountID, &f.TelegramAccountName,
		&f.Name, &f.MessageText, &f.ImageURL,
		&f.MaxPushes, &f.IntervalMinutes, &f.AllowedStartHour, &f.AllowedEndHour, &f.IsActive, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (r *Repository) ListFlows(tenantID string) ([]*FollowUpFlow, error) {
	query := flowSelectColumns + `
		WHERE f.tenant_id = $1
		ORDER BY f.created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var flows []*FollowUpFlow
	for rows.Next() {
		f, err := scanFlow(rows.Scan)
		if err != nil {
			return nil, err
		}
		flows = append(flows, f)
	}
	return flows, nil
}

func (r *Repository) GetFlow(tenantID, id string) (*FollowUpFlow, error) {
	query := flowSelectColumns + `
		WHERE f.id = $1 AND f.tenant_id = $2
	`
	return scanFlow(r.db.DB.QueryRow(query, id, tenantID).Scan)
}

func (r *Repository) UpdateFlow(flow *FollowUpFlow) error {
	if flow.ChannelType == "" {
		flow.ChannelType = "line"
	}
	query := `
		UPDATE follow_up_flows SET channel_type = $1, line_account_id = $2, whatsapp_account_id = $3, waha_account_id = $4, telegram_account_id = $5,
		       name = $6, message_text = $7, image_url = $8,
		       max_pushes = $9, interval_minutes = $10, allowed_start_hour = $11, allowed_end_hour = $12, is_active = $13, updated_at = NOW()
		WHERE id = $14 AND tenant_id = $15
	`
	_, err := r.db.DB.Exec(query, flow.ChannelType, nullIfEmpty(flow.LineAccountID), nullIfEmpty(flow.WhatsappAccountID), nullIfEmpty(flow.WahaAccountID), nullIfEmpty(flow.TelegramAccountID),
		flow.Name, flow.MessageText, flow.ImageURL,
		flow.MaxPushes, flow.IntervalMinutes, flow.AllowedStartHour, flow.AllowedEndHour, flow.IsActive, flow.ID, flow.TenantID)
	return err
}

func (r *Repository) DeleteFlow(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM follow_up_flows WHERE id = $1 AND tenant_id = $2`, id, tenantID)
	return err
}

// --- Conversation Follow-Up ---

func (r *Repository) GetFollowUp(conversationID string) (*ConversationFollowUp, error) {
	query := `
		SELECT id, conversation_id, flow_id, payment_status, push_count, last_pushed_at, is_active, created_at, updated_at
		FROM conversation_follow_ups
		WHERE conversation_id = $1
		ORDER BY created_at DESC LIMIT 1
	`
	fu := &ConversationFollowUp{}
	var lastPushed sql.NullTime
	err := r.db.DB.QueryRow(query, conversationID).Scan(&fu.ID, &fu.ConversationID, &fu.FlowID, &fu.PaymentStatus, &fu.PushCount, &lastPushed, &fu.IsActive, &fu.CreatedAt, &fu.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if lastPushed.Valid {
		fu.LastPushedAt = &lastPushed.Time
	}
	return fu, nil
}

func (r *Repository) UpsertFollowUp(fu *ConversationFollowUp) error {
	query := `
		INSERT INTO conversation_follow_ups (id, conversation_id, flow_id, payment_status, push_count, last_pushed_at, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (conversation_id, flow_id) DO UPDATE SET
			payment_status = EXCLUDED.payment_status,
			push_count = EXCLUDED.push_count,
			last_pushed_at = EXCLUDED.last_pushed_at,
			is_active = EXCLUDED.is_active,
			updated_at = NOW()
	`
	_, err := r.db.DB.Exec(query, fu.ID, fu.ConversationID, fu.FlowID, fu.PaymentStatus, fu.PushCount, fu.LastPushedAt, fu.IsActive)
	return err
}

func (r *Repository) SetPaymentStatus(conversationID, status string) error {
	if status == "paid" {
		_, err := r.db.DB.Exec(`UPDATE conversation_follow_ups SET payment_status = 'paid', is_active = false, updated_at = NOW() WHERE conversation_id = $1`, conversationID)
		return err
	}
	// For "pending", just update status — the follow-up activation is handled separately
	_, err := r.db.DB.Exec(`UPDATE conversation_follow_ups SET payment_status = 'pending', is_active = true, updated_at = NOW() WHERE conversation_id = $1`, conversationID)
	return err
}

func (r *Repository) UpdatePushResult(followUpID string, pushCount int, now time.Time) error {
	_, err := r.db.DB.Exec(`UPDATE conversation_follow_ups SET push_count = $1, last_pushed_at = $2, updated_at = NOW() WHERE id = $3`, pushCount, now, followUpID)
	return err
}

func (r *Repository) DeactivateFollowUp(followUpID string) error {
	_, err := r.db.DB.Exec(`UPDATE conversation_follow_ups SET is_active = false, updated_at = NOW() WHERE id = $1`, followUpID)
	return err
}

// GetPendingPushes returns all follow-ups that need to be pushed now
func (r *Repository) GetPendingPushes(currentHour int) ([]*PendingPush, error) {
	query := `
		SELECT cfu.id, cfu.conversation_id, cfu.flow_id, COALESCE(f.channel_type, 'line'),
		       COALESCE(f.line_account_id::text, ''), COALESCE(f.whatsapp_account_id::text, ''), COALESCE(f.waha_account_id::text, ''), COALESCE(f.telegram_account_id::text, ''),
		       c.customer_id, c.chat_id,
		       f.message_text, COALESCE(f.image_url, ''), cfu.push_count, f.max_pushes
		FROM conversation_follow_ups cfu
		JOIN follow_up_flows f ON cfu.flow_id = f.id
		JOIN conversations c ON cfu.conversation_id = c.id
		WHERE cfu.is_active = true
		  AND cfu.payment_status = 'pending'
		  AND f.is_active = true
		  AND cfu.push_count < f.max_pushes
		  AND (
		    CASE WHEN f.allowed_start_hour <= f.allowed_end_hour
		      THEN $1 >= f.allowed_start_hour AND $1 < f.allowed_end_hour
		      ELSE $1 >= f.allowed_start_hour OR $1 < f.allowed_end_hour
		    END
		  )
		  AND (cfu.last_pushed_at IS NULL OR cfu.last_pushed_at + (f.interval_minutes || ' minutes')::interval <= NOW())
	`
	rows, err := r.db.DB.Query(query, currentHour)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pushes []*PendingPush
	for rows.Next() {
		p := &PendingPush{}
		if err := rows.Scan(&p.FollowUpID, &p.ConversationID, &p.FlowID, &p.ChannelType,
			&p.LineAccountID, &p.WhatsappAccountID, &p.WahaAccountID, &p.TelegramAccountID,
			&p.CustomerID, &p.ChatID,
			&p.MessageText, &p.ImageURL, &p.PushCount, &p.MaxPushes); err != nil {
			return nil, err
		}
		pushes = append(pushes, p)
	}
	return pushes, nil
}

// GetDefaultFlowForChannel returns the first active flow for the given channel account.
// For "whatsapp", accountID may be either an official whatsapp_accounts.id or a
// waha_accounts.id — both share the "whatsapp" channel type.
func (r *Repository) GetDefaultFlowForChannel(channelType, accountID string) (*FollowUpFlow, error) {
	var condition string
	switch channelType {
	case "whatsapp":
		condition = "(f.whatsapp_account_id = $2 OR f.waha_account_id = $2)"
	case "telegram":
		condition = "f.telegram_account_id = $2"
	default:
		channelType = "line"
		condition = "f.line_account_id = $2"
	}
	query := flowSelectColumns + `
		WHERE f.channel_type = $1 AND ` + condition + ` AND f.is_active = true
		ORDER BY f.created_at ASC LIMIT 1
	`
	return scanFlow(r.db.DB.QueryRow(query, channelType, accountID).Scan)
}

// GetConversationChannel resolves the channel type and account id for a conversation.
// The raw platform column isn't reliably populated by every channel's writer, so it's
// derived from which account id is set (mirrors inbox.Repository's platform fallback).
func (r *Repository) GetConversationChannel(conversationID string) (channelType, accountID string, err error) {
	var platform string
	var lineID, whatsappID, wahaID, telegramID sql.NullString
	query := `
		SELECT COALESCE(platform, CASE
		           WHEN line_account_id IS NOT NULL THEN 'line'
		           WHEN telegram_account_id IS NOT NULL THEN 'telegram'
		           WHEN whatsapp_account_id IS NOT NULL THEN 'whatsapp'
		           WHEN waha_account_id IS NOT NULL THEN 'whatsapp'
		           ELSE 'line' END),
		       line_account_id::text, whatsapp_account_id::text, waha_account_id::text, telegram_account_id::text
		FROM conversations WHERE id = $1
	`
	if err = r.db.DB.QueryRow(query, conversationID).Scan(&platform, &lineID, &whatsappID, &wahaID, &telegramID); err != nil {
		return "", "", err
	}
	switch platform {
	case "whatsapp":
		id := whatsappID.String
		if id == "" {
			id = wahaID.String
		}
		return "whatsapp", id, nil
	case "telegram":
		return "telegram", telegramID.String, nil
	default:
		return "line", lineID.String, nil
	}
}
