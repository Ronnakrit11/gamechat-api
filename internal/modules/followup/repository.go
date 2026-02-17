package followup

import (
	"database/sql"
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type FollowUpFlow struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenantId"`
	LineAccountID    string    `json:"lineAccountId"`
	LineAccountName  string    `json:"lineAccountName,omitempty"`
	Name             string    `json:"name"`
	MessageText      string    `json:"messageText"`
	ImageURL         string    `json:"imageUrl,omitempty"`
	MaxPushes        int       `json:"maxPushes"`
	IntervalMinutes  int       `json:"intervalMinutes"`
	AllowedStartHour int       `json:"allowedStartHour"`
	AllowedEndHour   int       `json:"allowedEndHour"`
	IsActive         bool      `json:"isActive"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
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
	FollowUpID     string
	ConversationID string
	FlowID         string
	LineAccountID  string
	CustomerID     string
	MessageText    string
	ImageURL       string
	PushCount      int
	MaxPushes      int
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// --- Flow CRUD ---

func (r *Repository) CreateFlow(flow *FollowUpFlow) error {
	query := `
		INSERT INTO follow_up_flows (id, tenant_id, line_account_id, name, message_text, image_url, max_pushes, interval_minutes, allowed_start_hour, allowed_end_hour, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.DB.Exec(query, flow.ID, flow.TenantID, flow.LineAccountID, flow.Name, flow.MessageText, flow.ImageURL, flow.MaxPushes, flow.IntervalMinutes, flow.AllowedStartHour, flow.AllowedEndHour, flow.IsActive)
	return err
}

func (r *Repository) ListFlows(tenantID string) ([]*FollowUpFlow, error) {
	query := `
		SELECT f.id, f.tenant_id, f.line_account_id, COALESCE(la.name, ''), f.name, f.message_text, COALESCE(f.image_url, ''),
		       f.max_pushes, f.interval_minutes, f.allowed_start_hour, f.allowed_end_hour, f.is_active, f.created_at, f.updated_at
		FROM follow_up_flows f
		LEFT JOIN line_accounts la ON f.line_account_id = la.id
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
		f := &FollowUpFlow{}
		if err := rows.Scan(&f.ID, &f.TenantID, &f.LineAccountID, &f.LineAccountName, &f.Name, &f.MessageText, &f.ImageURL,
			&f.MaxPushes, &f.IntervalMinutes, &f.AllowedStartHour, &f.AllowedEndHour, &f.IsActive, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		flows = append(flows, f)
	}
	return flows, nil
}

func (r *Repository) GetFlow(tenantID, id string) (*FollowUpFlow, error) {
	query := `
		SELECT f.id, f.tenant_id, f.line_account_id, COALESCE(la.name, ''), f.name, f.message_text, COALESCE(f.image_url, ''),
		       f.max_pushes, f.interval_minutes, f.allowed_start_hour, f.allowed_end_hour, f.is_active, f.created_at, f.updated_at
		FROM follow_up_flows f
		LEFT JOIN line_accounts la ON f.line_account_id = la.id
		WHERE f.id = $1 AND f.tenant_id = $2
	`
	f := &FollowUpFlow{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(&f.ID, &f.TenantID, &f.LineAccountID, &f.LineAccountName, &f.Name, &f.MessageText, &f.ImageURL,
		&f.MaxPushes, &f.IntervalMinutes, &f.AllowedStartHour, &f.AllowedEndHour, &f.IsActive, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (r *Repository) UpdateFlow(flow *FollowUpFlow) error {
	query := `
		UPDATE follow_up_flows SET name = $1, line_account_id = $2, message_text = $3, image_url = $4,
		       max_pushes = $5, interval_minutes = $6, allowed_start_hour = $7, allowed_end_hour = $8, is_active = $9, updated_at = NOW()
		WHERE id = $10 AND tenant_id = $11
	`
	_, err := r.db.DB.Exec(query, flow.Name, flow.LineAccountID, flow.MessageText, flow.ImageURL,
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
		SELECT cfu.id, cfu.conversation_id, cfu.flow_id, f.line_account_id, c.customer_id,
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
		if err := rows.Scan(&p.FollowUpID, &p.ConversationID, &p.FlowID, &p.LineAccountID, &p.CustomerID,
			&p.MessageText, &p.ImageURL, &p.PushCount, &p.MaxPushes); err != nil {
			return nil, err
		}
		pushes = append(pushes, p)
	}
	return pushes, nil
}

// GetDefaultFlowForLineAccount returns the first active flow for a LINE account
func (r *Repository) GetDefaultFlowForLineAccount(lineAccountID string) (*FollowUpFlow, error) {
	query := `
		SELECT id, tenant_id, line_account_id, '', name, message_text, COALESCE(image_url, ''),
		       max_pushes, interval_minutes, allowed_start_hour, allowed_end_hour, is_active, created_at, updated_at
		FROM follow_up_flows
		WHERE line_account_id = $1 AND is_active = true
		ORDER BY created_at ASC LIMIT 1
	`
	f := &FollowUpFlow{}
	err := r.db.DB.QueryRow(query, lineAccountID).Scan(&f.ID, &f.TenantID, &f.LineAccountID, &f.LineAccountName, &f.Name, &f.MessageText, &f.ImageURL,
		&f.MaxPushes, &f.IntervalMinutes, &f.AllowedStartHour, &f.AllowedEndHour, &f.IsActive, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return f, nil
}
