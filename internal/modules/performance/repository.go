package performance

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type AdminPerformance struct {
	AdminID           string    `json:"adminId"`
	AdminName         string    `json:"adminName"`
	AdminEmail        string    `json:"adminEmail"`
	WorkShiftID       *string   `json:"workShiftId"`
	WorkShiftName     string    `json:"workShiftName"`
	WorkShiftStart    string    `json:"workShiftStart"`
	WorkShiftEnd      string    `json:"workShiftEnd"`
	TotalConversations int      `json:"totalConversations"`
	TotalMessages     int       `json:"totalMessages"`
	AvgResponseTime   float64   `json:"avgResponseTime"` // in seconds
	SlowResponses     int       `json:"slowResponses"`   // responses > 15 min within shift
	WarningCount      int       `json:"warningCount"`    // number of times warned
	IsOnShift         bool      `json:"isOnShift"`
}

type SlowResponse struct {
	AdminID          string    `json:"adminId"`
	AdminName        string    `json:"adminName"`
	ConversationID   string    `json:"conversationId"`
	CustomerName     string    `json:"customerName"`
	ChannelType      string    `json:"channelType"`
	CustomerMessage  time.Time `json:"customerMessageTime"`
	AdminResponse    *time.Time `json:"adminResponseTime"`
	ResponseTimeSec  float64   `json:"responseTimeSec"`
	IsWithinShift    bool      `json:"isWithinShift"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// GetAdminPerformance returns performance metrics for all admins in a tenant
func (r *Repository) GetAdminPerformance(tenantID string, startDate, endDate time.Time) ([]*AdminPerformance, error) {
	query := `
		WITH admin_responses AS (
			SELECT 
				a.id as admin_id,
				a.name as admin_name,
				a.email as admin_email,
				a.work_shift_id,
				ws.name as work_shift_name,
				ws.start_time::text as work_shift_start,
				ws.end_time::text as work_shift_end,
				c.id as conversation_id,
				m1.created_at as customer_msg_time,
				m2.created_at as admin_response_time,
				EXTRACT(EPOCH FROM (m2.created_at - m1.created_at)) as response_time_sec
			FROM admins a
			LEFT JOIN work_shifts ws ON a.work_shift_id = ws.id
			LEFT JOIN admin_channel_assignments aca ON a.id = aca.admin_id
			LEFT JOIN conversations c ON (
				(aca.channel_type = 'line' AND c.line_account_id IS NOT NULL AND c.line_account_id::text = aca.channel_id::text) OR
				(aca.channel_type = 'facebook' AND c.facebook_page_id IS NOT NULL AND c.facebook_page_id::text = aca.channel_id::text) OR
				(aca.channel_type = 'telegram' AND c.telegram_account_id IS NOT NULL AND c.telegram_account_id::text = aca.channel_id::text)
			)
			LEFT JOIN messages m1 ON c.id = m1.conversation_id AND m1.sender = 'customer'
			LEFT JOIN messages m2 ON c.id = m2.conversation_id AND m2.sender = 'admin' AND m2.created_at > m1.created_at
			WHERE a.tenant_id = $1
			AND a.status = 'active'
			AND a.role != 'manager'
			AND (m1.created_at IS NULL OR m1.created_at BETWEEN $2 AND $3)
		),
		admin_stats AS (
			SELECT 
				admin_id,
				admin_name,
				admin_email,
				work_shift_id,
				COALESCE(work_shift_name, '') as work_shift_name,
				COALESCE(work_shift_start, '') as work_shift_start,
				COALESCE(work_shift_end, '') as work_shift_end,
				COUNT(DISTINCT conversation_id) as total_conversations,
				COUNT(CASE WHEN customer_msg_time IS NOT NULL THEN 1 END) as total_messages,
				COALESCE(AVG(response_time_sec), 0) as avg_response_time,
				COUNT(CASE WHEN response_time_sec > 900 THEN 1 END) as slow_responses
			FROM admin_responses
			GROUP BY admin_id, admin_name, admin_email, work_shift_id, work_shift_name, work_shift_start, work_shift_end
		),
		warning_counts AS (
			SELECT admin_id, COUNT(*) as warning_count
			FROM admin_warnings
			WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3
			GROUP BY admin_id
		),
		slow_history_counts AS (
			SELECT admin_id, COUNT(*) as slow_count
			FROM slow_response_history
			WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3
			GROUP BY admin_id
		)
		SELECT 
			s.admin_id, s.admin_name, s.admin_email, s.work_shift_id,
			s.work_shift_name, s.work_shift_start, s.work_shift_end,
			s.total_conversations, s.total_messages, s.avg_response_time, 
			COALESCE(sh.slow_count, 0) as slow_responses,
			COALESCE(w.warning_count, 0) as warning_count
		FROM admin_stats s
		LEFT JOIN warning_counts w ON s.admin_id = w.admin_id
		LEFT JOIN slow_history_counts sh ON s.admin_id = sh.admin_id
		ORDER BY s.admin_name
	`

	rows, err := r.db.DB.Query(query, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*AdminPerformance
	now := time.Now()
	currentTime := now.Format("15:04:05")

	for rows.Next() {
		p := &AdminPerformance{}
		err := rows.Scan(
			&p.AdminID,
			&p.AdminName,
			&p.AdminEmail,
			&p.WorkShiftID,
			&p.WorkShiftName,
			&p.WorkShiftStart,
			&p.WorkShiftEnd,
			&p.TotalConversations,
			&p.TotalMessages,
			&p.AvgResponseTime,
			&p.SlowResponses,
			&p.WarningCount,
		)
		if err != nil {
			return nil, err
		}

		// Check if admin is currently on shift
		if p.WorkShiftStart != "" && p.WorkShiftEnd != "" {
			p.IsOnShift = currentTime >= p.WorkShiftStart && currentTime <= p.WorkShiftEnd
		}

		results = append(results, p)
	}

	return results, nil
}

// GetSlowResponses returns conversations where admin response was > 15 minutes within their shift
func (r *Repository) GetSlowResponses(tenantID string, startDate, endDate time.Time) ([]*SlowResponse, error) {
	query := `
		WITH customer_messages AS (
			SELECT 
				a.id as admin_id,
				a.name as admin_name,
				ws.start_time as shift_start,
				ws.end_time as shift_end,
				c.id as conversation_id,
				c.customer_name,
				CASE 
					WHEN c.line_account_id IS NOT NULL THEN 'line'
					WHEN c.facebook_page_id IS NOT NULL THEN 'facebook'
					WHEN c.telegram_account_id IS NOT NULL THEN 'telegram'
					ELSE 'unknown'
				END as channel_type,
				m.created_at as customer_msg_time,
				m.id as msg_id
			FROM admins a
			JOIN admin_channel_assignments aca ON a.id = aca.admin_id
			JOIN conversations c ON (
				(aca.channel_type = 'line' AND c.line_account_id IS NOT NULL AND c.line_account_id::text = aca.channel_id::text) OR
				(aca.channel_type = 'facebook' AND c.facebook_page_id IS NOT NULL AND c.facebook_page_id::text = aca.channel_id::text) OR
				(aca.channel_type = 'telegram' AND c.telegram_account_id IS NOT NULL AND c.telegram_account_id::text = aca.channel_id::text)
			)
			JOIN messages m ON c.id = m.conversation_id AND m.sender = 'customer'
			LEFT JOIN work_shifts ws ON a.work_shift_id = ws.id
			WHERE a.tenant_id = $1
			AND a.status = 'active'
			AND a.role != 'manager'
			AND m.created_at BETWEEN $2 AND $3
		),
		with_responses AS (
			SELECT 
				cm.*,
				(
					SELECT MIN(m2.created_at)
					FROM messages m2
					WHERE m2.conversation_id = cm.conversation_id
					AND m2.sender = 'admin'
					AND m2.created_at > cm.customer_msg_time
				) as admin_response_time
			FROM customer_messages cm
		)
		SELECT 
			admin_id,
			admin_name,
			conversation_id,
			customer_name,
			channel_type,
			customer_msg_time,
			admin_response_time,
			COALESCE(EXTRACT(EPOCH FROM (admin_response_time - customer_msg_time)), 0) as response_time_sec,
			CASE 
				WHEN shift_start IS NULL OR shift_end IS NULL THEN true
				WHEN customer_msg_time::time >= shift_start AND customer_msg_time::time <= shift_end THEN true
				ELSE false
			END as is_within_shift
		FROM with_responses
		WHERE (
			admin_response_time IS NULL 
			OR EXTRACT(EPOCH FROM (admin_response_time - customer_msg_time)) > 900
		)
		AND (
			shift_start IS NULL 
			OR shift_end IS NULL 
			OR (customer_msg_time::time >= shift_start AND customer_msg_time::time <= shift_end)
		)
		ORDER BY customer_msg_time DESC
		LIMIT 100
	`

	rows, err := r.db.DB.Query(query, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*SlowResponse
	for rows.Next() {
		s := &SlowResponse{}
		err := rows.Scan(
			&s.AdminID,
			&s.AdminName,
			&s.ConversationID,
			&s.CustomerName,
			&s.ChannelType,
			&s.CustomerMessage,
			&s.AdminResponse,
			&s.ResponseTimeSec,
			&s.IsWithinShift,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, s)
	}

	return results, nil
}

// GetPendingResponses returns conversations waiting for admin response within their shift
func (r *Repository) GetPendingResponses(tenantID string) ([]*SlowResponse, error) {
	query := `
		WITH latest_customer_messages AS (
			SELECT DISTINCT ON (c.id)
				a.id as admin_id,
				a.name as admin_name,
				ws.start_time as shift_start,
				ws.end_time as shift_end,
				c.id as conversation_id,
				c.customer_name,
				CASE 
					WHEN c.line_account_id IS NOT NULL THEN 'line'
					WHEN c.facebook_page_id IS NOT NULL THEN 'facebook'
					WHEN c.telegram_account_id IS NOT NULL THEN 'telegram'
					ELSE 'unknown'
				END as channel_type,
				m.created_at as customer_msg_time
			FROM admins a
			JOIN admin_channel_assignments aca ON a.id = aca.admin_id
			JOIN conversations c ON (
				(aca.channel_type = 'line' AND c.line_account_id IS NOT NULL AND c.line_account_id::text = aca.channel_id::text) OR
				(aca.channel_type = 'facebook' AND c.facebook_page_id IS NOT NULL AND c.facebook_page_id::text = aca.channel_id::text) OR
				(aca.channel_type = 'telegram' AND c.telegram_account_id IS NOT NULL AND c.telegram_account_id::text = aca.channel_id::text)
			)
			JOIN messages m ON c.id = m.conversation_id AND m.sender = 'customer'
			LEFT JOIN work_shifts ws ON a.work_shift_id = ws.id
			WHERE a.tenant_id = $1
			AND a.status = 'active'
			AND a.role != 'manager'
			AND c.status = 'open'
			ORDER BY c.id, m.created_at DESC
		)
		SELECT 
			admin_id,
			admin_name,
			conversation_id,
			customer_name,
			channel_type,
			customer_msg_time,
			NULL::timestamp as admin_response_time,
			EXTRACT(EPOCH FROM (NOW() - customer_msg_time)) as response_time_sec,
			CASE 
				WHEN shift_start IS NULL OR shift_end IS NULL THEN true
				WHEN NOW()::time >= shift_start AND NOW()::time <= shift_end THEN true
				ELSE false
			END as is_within_shift
		FROM latest_customer_messages
		WHERE NOT EXISTS (
			SELECT 1 FROM messages m2 
			WHERE m2.conversation_id = latest_customer_messages.conversation_id 
			AND m2.sender = 'admin' 
			AND m2.created_at > customer_msg_time
		)
		AND NOT EXISTS (
			SELECT 1 FROM admin_warnings aw
			WHERE aw.conversation_id = latest_customer_messages.conversation_id
			AND aw.created_at > customer_msg_time
		)
		AND (
			shift_start IS NULL 
			OR shift_end IS NULL 
			OR ((NOW() AT TIME ZONE 'Asia/Bangkok')::time >= shift_start AND (NOW() AT TIME ZONE 'Asia/Bangkok')::time <= shift_end)
		)
		AND EXTRACT(EPOCH FROM (NOW() - customer_msg_time)) > 900
		ORDER BY customer_msg_time ASC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*SlowResponse
	for rows.Next() {
		s := &SlowResponse{}
		err := rows.Scan(
			&s.AdminID,
			&s.AdminName,
			&s.ConversationID,
			&s.CustomerName,
			&s.ChannelType,
			&s.CustomerMessage,
			&s.AdminResponse,
			&s.ResponseTimeSec,
			&s.IsWithinShift,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, s)
	}

	return results, nil
}

// CreateWarning records a warning for an admin
func (r *Repository) CreateWarning(adminID, tenantID, conversationID, warningType string) error {
	query := `
		INSERT INTO admin_warnings (admin_id, tenant_id, conversation_id, warning_type)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.DB.Exec(query, adminID, tenantID, conversationID, warningType)
	return err
}

// GetWarningCount returns the number of warnings for an admin in a date range
func (r *Repository) GetWarningCount(adminID, tenantID string, startDate, endDate time.Time) (int, error) {
	query := `
		SELECT COUNT(*) FROM admin_warnings
		WHERE admin_id = $1 AND tenant_id = $2 AND created_at BETWEEN $3 AND $4
	`
	var count int
	err := r.db.DB.QueryRow(query, adminID, tenantID, startDate, endDate).Scan(&count)
	return count, err
}

// SlowResponseHistory represents a slow response record
type SlowResponseHistory struct {
	ID                  string    `json:"id"`
	AdminID             string    `json:"adminId"`
	AdminName           string    `json:"adminName"`
	TenantID            string    `json:"tenantId"`
	ConversationID      *string   `json:"conversationId"`
	CustomerName        string    `json:"customerName"`
	ChannelType         string    `json:"channelType"`
	CustomerMessageTime time.Time `json:"customerMessageTime"`
	AdminResponseTime   *time.Time `json:"adminResponseTime"`
	ResponseTimeSeconds int       `json:"responseTimeSeconds"`
	WasWarned           bool      `json:"wasWarned"`
	CreatedAt           time.Time `json:"createdAt"`
}

// CreateSlowResponseHistory records a slow response in history
func (r *Repository) CreateSlowResponseHistory(adminID, tenantID, conversationID, customerName, channelType string, customerMsgTime time.Time, adminResponseTime *time.Time, responseTimeSec int, wasWarned bool) error {
	query := `
		INSERT INTO slow_response_history (admin_id, tenant_id, conversation_id, customer_name, channel_type, customer_message_time, admin_response_time, response_time_seconds, was_warned)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	var convID *string
	if conversationID != "" {
		convID = &conversationID
	}
	_, err := r.db.DB.Exec(query, adminID, tenantID, convID, customerName, channelType, customerMsgTime, adminResponseTime, responseTimeSec, wasWarned)
	return err
}

// GetSlowResponseHistory returns slow response history for a tenant
func (r *Repository) GetSlowResponseHistory(tenantID string, startDate, endDate time.Time, limit int) ([]*SlowResponseHistory, error) {
	query := `
		SELECT 
			srh.id,
			srh.admin_id,
			a.name as admin_name,
			srh.tenant_id,
			srh.conversation_id,
			COALESCE(srh.customer_name, '') as customer_name,
			COALESCE(srh.channel_type, '') as channel_type,
			srh.customer_message_time,
			srh.admin_response_time,
			srh.response_time_seconds,
			srh.was_warned,
			srh.created_at
		FROM slow_response_history srh
		JOIN admins a ON srh.admin_id = a.id
		WHERE srh.tenant_id = $1 AND srh.created_at BETWEEN $2 AND $3
		ORDER BY srh.created_at DESC
		LIMIT $4
	`
	rows, err := r.db.DB.Query(query, tenantID, startDate, endDate, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*SlowResponseHistory
	for rows.Next() {
		h := &SlowResponseHistory{}
		err := rows.Scan(
			&h.ID,
			&h.AdminID,
			&h.AdminName,
			&h.TenantID,
			&h.ConversationID,
			&h.CustomerName,
			&h.ChannelType,
			&h.CustomerMessageTime,
			&h.AdminResponseTime,
			&h.ResponseTimeSeconds,
			&h.WasWarned,
			&h.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, h)
	}

	return results, nil
}
