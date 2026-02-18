package appointment

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type StatsService struct {
	db *storage.Postgres
}

func NewStatsService(db *storage.Postgres) *StatsService {
	return &StatsService{db: db}
}

type MonthlyStats struct {
	Month           string  `json:"month"`
	TotalPatients   int     `json:"totalPatients"`
	NewPatients     int     `json:"newPatients"`
	TotalAppointments int  `json:"totalAppointments"`
	CompletedAppointments int `json:"completedAppointments"`
	CancelledAppointments int `json:"cancelledAppointments"`
	TotalRevenue    float64 `json:"totalRevenue"`
}

type PopularService struct {
	ServiceID   string  `json:"serviceId"`
	ServiceName string  `json:"serviceName"`
	Count       int     `json:"count"`
	Revenue     float64 `json:"revenue"`
}

type DashboardStats struct {
	Monthly         []MonthlyStats   `json:"monthly"`
	PopularServices []PopularService `json:"popularServices"`
	TodayRevenue    float64          `json:"todayRevenue"`
	MonthRevenue    float64          `json:"monthRevenue"`
	TotalPatients   int              `json:"totalPatients"`
	ActiveDoctors   int              `json:"activeDoctors"`
}

func (ss *StatsService) GetDashboardStats(tenantID string) (*DashboardStats, error) {
	stats := &DashboardStats{}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// Total patients
	ss.db.DB.QueryRow(`SELECT COUNT(*) FROM patients WHERE tenant_id = $1`, tenantID).Scan(&stats.TotalPatients)

	// Active doctors
	ss.db.DB.QueryRow(`SELECT COUNT(*) FROM doctors WHERE tenant_id = $1 AND is_active = true`, tenantID).Scan(&stats.ActiveDoctors)

	// Today's revenue from documents (invoices)
	ss.db.DB.QueryRow(`
		SELECT COALESCE(SUM(total), 0) FROM documents
		WHERE tenant_id = $1 AND document_type = 'invoice' AND created_at >= $2
	`, tenantID, todayStart).Scan(&stats.TodayRevenue)

	// Month revenue
	ss.db.DB.QueryRow(`
		SELECT COALESCE(SUM(total), 0) FROM documents
		WHERE tenant_id = $1 AND document_type = 'invoice' AND created_at >= $2
	`, tenantID, monthStart).Scan(&stats.MonthRevenue)

	// Monthly stats (last 6 months)
	for i := 5; i >= 0; i-- {
		m := now.AddDate(0, -i, 0)
		mStart := time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, m.Location())
		mEnd := mStart.AddDate(0, 1, 0)
		monthLabel := mStart.Format("2006-01")

		ms := MonthlyStats{Month: monthLabel}

		ss.db.DB.QueryRow(`
			SELECT COUNT(DISTINCT patient_id) FROM appointments
			WHERE tenant_id = $1 AND appointment_date >= $2 AND appointment_date < $3
		`, tenantID, mStart, mEnd).Scan(&ms.TotalPatients)

		ss.db.DB.QueryRow(`
			SELECT COUNT(*) FROM patients
			WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3
		`, tenantID, mStart, mEnd).Scan(&ms.NewPatients)

		ss.db.DB.QueryRow(`
			SELECT COUNT(*) FROM appointments
			WHERE tenant_id = $1 AND appointment_date >= $2 AND appointment_date < $3
		`, tenantID, mStart, mEnd).Scan(&ms.TotalAppointments)

		ss.db.DB.QueryRow(`
			SELECT COUNT(*) FROM appointments
			WHERE tenant_id = $1 AND appointment_date >= $2 AND appointment_date < $3 AND status = 'completed'
		`, tenantID, mStart, mEnd).Scan(&ms.CompletedAppointments)

		ss.db.DB.QueryRow(`
			SELECT COUNT(*) FROM appointments
			WHERE tenant_id = $1 AND appointment_date >= $2 AND appointment_date < $3 AND status = 'cancelled'
		`, tenantID, mStart, mEnd).Scan(&ms.CancelledAppointments)

		ss.db.DB.QueryRow(`
			SELECT COALESCE(SUM(total), 0) FROM documents
			WHERE tenant_id = $1 AND document_type = 'invoice' AND created_at >= $2 AND created_at < $3
		`, tenantID, mStart, mEnd).Scan(&ms.TotalRevenue)

		stats.Monthly = append(stats.Monthly, ms)
	}

	// Popular services (top 10 this month)
	rows, err := ss.db.DB.Query(`
		SELECT COALESCE(cs.id::text, ''), COALESCE(cs.name, 'ไม่ระบุ'), COUNT(*) as cnt, COALESCE(SUM(cs.price), 0) as rev
		FROM appointments a
		LEFT JOIN clinic_services cs ON a.service_id = cs.id
		WHERE a.tenant_id = $1 AND a.appointment_date >= $2 AND a.status != 'cancelled'
		GROUP BY cs.id, cs.name
		ORDER BY cnt DESC
		LIMIT 10
	`, tenantID, monthStart)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			ps := PopularService{}
			rows.Scan(&ps.ServiceID, &ps.ServiceName, &ps.Count, &ps.Revenue)
			stats.PopularServices = append(stats.PopularServices, ps)
		}
	}

	if stats.Monthly == nil {
		stats.Monthly = []MonthlyStats{}
	}
	if stats.PopularServices == nil {
		stats.PopularServices = []PopularService{}
	}

	return stats, nil
}
