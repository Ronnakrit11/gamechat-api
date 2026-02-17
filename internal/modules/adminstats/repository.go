package adminstats

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type AdminStat struct {
	AdminID         string  `json:"adminId"`
	AdminName       string  `json:"adminName"`
	AdminEmail      string  `json:"adminEmail"`
	TotalMessages   int     `json:"totalMessages"`
	AvgResponseTime float64 `json:"avgResponseTime"` // in minutes
	TotalResponses  int     `json:"totalResponses"`
}

type DailyStats struct {
	Date            string  `json:"date"`
	TotalMessages   int     `json:"totalMessages"`
	TotalResponses  int     `json:"totalResponses"`
	AvgResponseTime float64 `json:"avgResponseTime"` // in minutes
}

type AdminDailyStats struct {
	AdminID    string       `json:"adminId"`
	AdminName  string       `json:"adminName"`
	DailyStats []DailyStats `json:"dailyStats"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetAdminStats(tenantID string, startDate, endDate time.Time) ([]*AdminStat, error) {
	query := `
		WITH msg_with_prev AS (
			SELECT 
				m.id,
				m.conversation_id,
				m.sender,
				m.created_at,
				LAG(m.sender) OVER (PARTITION BY m.conversation_id ORDER BY m.created_at) as prev_sender,
				LAG(m.created_at) OVER (PARTITION BY m.conversation_id ORDER BY m.created_at) as prev_created_at
			FROM messages m
			WHERE m.created_at BETWEEN $2 AND $3
		)
		SELECT 
			a.id as admin_id,
			a.name as admin_name,
			a.email as admin_email,
			COALESCE(COUNT(mp.id) FILTER (WHERE mp.sender = 'agent'), 0) as total_messages,
			COALESCE(AVG(EXTRACT(EPOCH FROM (mp.created_at - mp.prev_created_at)) / 60) FILTER (WHERE mp.sender = 'agent' AND mp.prev_sender = 'customer'), 0) as avg_response_time,
			COALESCE(COUNT(mp.id) FILTER (WHERE mp.sender = 'agent' AND mp.prev_sender = 'customer'), 0) as total_responses
		FROM admins a
		LEFT JOIN admin_channel_assignments aca ON a.id = aca.admin_id
		LEFT JOIN conversations c ON (
			(aca.channel_type = 'line' AND c.line_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'facebook' AND c.facebook_page_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'telegram' AND c.telegram_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'wasender' AND c.wasender_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'instagram' AND c.instagram_account_id::text = aca.channel_id::text)
		)
		LEFT JOIN msg_with_prev mp ON c.id = mp.conversation_id
		WHERE a.tenant_id = $1
		AND a.status = 'active'
		AND a.role != 'manager'
		GROUP BY a.id, a.name, a.email
		ORDER BY total_messages DESC
	`

	rows, err := r.db.DB.Query(query, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []*AdminStat
	for rows.Next() {
		stat := &AdminStat{}
		err := rows.Scan(
			&stat.AdminID,
			&stat.AdminName,
			&stat.AdminEmail,
			&stat.TotalMessages,
			&stat.AvgResponseTime,
			&stat.TotalResponses,
		)
		if err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

func (r *Repository) GetAdminDailyStats(tenantID string, startDate, endDate time.Time) ([]*AdminDailyStats, error) {
	query := `
		WITH msg_with_prev AS (
			SELECT 
				m.id,
				m.conversation_id,
				m.sender,
				m.created_at,
				DATE(m.created_at) as msg_date,
				LAG(m.sender) OVER (PARTITION BY m.conversation_id ORDER BY m.created_at) as prev_sender,
				LAG(m.created_at) OVER (PARTITION BY m.conversation_id ORDER BY m.created_at) as prev_created_at
			FROM messages m
			WHERE m.created_at BETWEEN $2 AND $3
		)
		SELECT 
			a.id as admin_id,
			a.name as admin_name,
			mp.msg_date,
			COALESCE(COUNT(mp.id) FILTER (WHERE mp.sender = 'agent'), 0) as total_messages,
			COALESCE(COUNT(mp.id) FILTER (WHERE mp.sender = 'agent' AND mp.prev_sender = 'customer'), 0) as total_responses,
			COALESCE(AVG(EXTRACT(EPOCH FROM (mp.created_at - mp.prev_created_at)) / 60) FILTER (WHERE mp.sender = 'agent' AND mp.prev_sender = 'customer'), 0) as avg_response_time
		FROM admins a
		JOIN admin_channel_assignments aca ON a.id = aca.admin_id
		JOIN conversations c ON (
			(aca.channel_type = 'line' AND c.line_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'facebook' AND c.facebook_page_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'telegram' AND c.telegram_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'wasender' AND c.wasender_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'instagram' AND c.instagram_account_id::text = aca.channel_id::text)
		)
		JOIN msg_with_prev mp ON c.id = mp.conversation_id
		WHERE a.tenant_id = $1
		AND a.status = 'active'
		AND a.role != 'manager'
		AND mp.msg_date IS NOT NULL
		GROUP BY a.id, a.name, mp.msg_date
		ORDER BY a.id, mp.msg_date
	`

	rows, err := r.db.DB.Query(query, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	adminMap := make(map[string]*AdminDailyStats)
	for rows.Next() {
		var adminID, adminName string
		var msgDate time.Time
		var totalMessages int
		var totalResponses int
		var avgResponseTime float64

		err := rows.Scan(&adminID, &adminName, &msgDate, &totalMessages, &totalResponses, &avgResponseTime)
		if err != nil {
			return nil, err
		}

		if _, exists := adminMap[adminID]; !exists {
			adminMap[adminID] = &AdminDailyStats{
				AdminID:    adminID,
				AdminName:  adminName,
				DailyStats: []DailyStats{},
			}
		}

		adminMap[adminID].DailyStats = append(adminMap[adminID].DailyStats, DailyStats{
			Date:            msgDate.Format("2006-01-02"),
			TotalMessages:   totalMessages,
			TotalResponses:  totalResponses,
			AvgResponseTime: avgResponseTime,
		})
	}

	var result []*AdminDailyStats
	for _, v := range adminMap {
		result = append(result, v)
	}

	return result, nil
}

type HourlyStats struct {
	DayOfWeek int `json:"dayOfWeek"` // 0=Sunday, 1=Monday, ..., 6=Saturday
	Hour      int `json:"hour"`      // 0-23
	Count     int `json:"count"`
	Responses int `json:"responses"`
}

type AdminHourlyStats struct {
	AdminID     string        `json:"adminId"`
	AdminName   string        `json:"adminName"`
	HourlyStats []HourlyStats `json:"hourlyStats"`
}

func (r *Repository) GetAdminHourlyStats(tenantID string, startDate, endDate time.Time) ([]*AdminHourlyStats, error) {
	query := `
		WITH msg_with_prev AS (
			SELECT 
				m.id,
				m.conversation_id,
				m.sender,
				m.created_at,
				EXTRACT(DOW FROM m.created_at) as day_of_week,
				EXTRACT(HOUR FROM m.created_at) as hour,
				LAG(m.sender) OVER (PARTITION BY m.conversation_id ORDER BY m.created_at) as prev_sender
			FROM messages m
			WHERE m.created_at BETWEEN $2 AND $3
		)
		SELECT 
			a.id as admin_id,
			a.name as admin_name,
			mp.day_of_week::int,
			mp.hour::int,
			COALESCE(COUNT(mp.id) FILTER (WHERE mp.sender = 'agent'), 0) as total_messages,
			COALESCE(COUNT(mp.id) FILTER (WHERE mp.sender = 'agent' AND mp.prev_sender = 'customer'), 0) as total_responses
		FROM admins a
		JOIN admin_channel_assignments aca ON a.id = aca.admin_id
		JOIN conversations c ON (
			(aca.channel_type = 'line' AND c.line_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'facebook' AND c.facebook_page_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'telegram' AND c.telegram_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'wasender' AND c.wasender_account_id::text = aca.channel_id::text) OR
			(aca.channel_type = 'instagram' AND c.instagram_account_id::text = aca.channel_id::text)
		)
		JOIN msg_with_prev mp ON c.id = mp.conversation_id
		WHERE a.tenant_id = $1
		AND a.status = 'active'
		AND a.role != 'manager'
		GROUP BY a.id, a.name, mp.day_of_week, mp.hour
		ORDER BY a.id, mp.day_of_week, mp.hour
	`

	rows, err := r.db.DB.Query(query, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	adminMap := make(map[string]*AdminHourlyStats)
	for rows.Next() {
		var adminID, adminName string
		var dayOfWeek, hour, totalMessages, totalResponses int

		err := rows.Scan(&adminID, &adminName, &dayOfWeek, &hour, &totalMessages, &totalResponses)
		if err != nil {
			return nil, err
		}

		if _, exists := adminMap[adminID]; !exists {
			adminMap[adminID] = &AdminHourlyStats{
				AdminID:     adminID,
				AdminName:   adminName,
				HourlyStats: []HourlyStats{},
			}
		}

		adminMap[adminID].HourlyStats = append(adminMap[adminID].HourlyStats, HourlyStats{
			DayOfWeek: dayOfWeek,
			Hour:      hour,
			Count:     totalMessages,
			Responses: totalResponses,
		})
	}

	var result []*AdminHourlyStats
	for _, v := range adminMap {
		result = append(result, v)
	}

	return result, nil
}
