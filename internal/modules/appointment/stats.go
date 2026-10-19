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
	Month                 string  `json:"month"`
	TotalPatients         int     `json:"totalPatients"`
	NewPatients           int     `json:"newPatients"`
	TotalAppointments     int     `json:"totalAppointments"`
	CompletedAppointments int     `json:"completedAppointments"`
	CancelledAppointments int     `json:"cancelledAppointments"`
	TotalRevenue          float64 `json:"totalRevenue"`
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
	// Month income split by where the money came from (all read from the ERP ledger)
	MonthCourseRevenue    float64 `json:"monthCourseRevenue"`
	MonthTreatmentRevenue float64 `json:"monthTreatmentRevenue"`
	MonthOtherRevenue     float64 `json:"monthOtherRevenue"`
	// Doctor fees earned but not yet paid out, and paid out this month
	PendingDoctorFee   float64 `json:"pendingDoctorFee"`
	MonthDoctorFeePaid float64 `json:"monthDoctorFeePaid"`
	TotalPatients      int     `json:"totalPatients"`
	ActiveDoctors      int     `json:"activeDoctors"`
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

	// Revenue = money actually received, read from the same ERP ledger as /erp-dashboard
	ss.db.DB.QueryRow(`
		SELECT COALESCE(SUM(amount), 0) FROM finance_transactions
		WHERE tenant_id = $1 AND type = 'income' AND transaction_date >= $2::date
	`, tenantID, todayStart).Scan(&stats.TodayRevenue)

	// Month revenue
	ss.db.DB.QueryRow(`
		SELECT COALESCE(SUM(amount), 0),
			COALESCE(SUM(CASE WHEN reference_type = 'course_purchase' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN reference_type = 'opd_visit' THEN amount ELSE 0 END), 0)
		FROM finance_transactions
		WHERE tenant_id = $1 AND type = 'income' AND transaction_date >= $2::date
	`, tenantID, monthStart).Scan(&stats.MonthRevenue, &stats.MonthCourseRevenue, &stats.MonthTreatmentRevenue)
	stats.MonthOtherRevenue = stats.MonthRevenue - stats.MonthCourseRevenue - stats.MonthTreatmentRevenue

	ss.db.DB.QueryRow(`
		SELECT
		 (SELECT COALESCE(SUM(doctor_fee),0) FROM course_usage_logs WHERE tenant_id=$1 AND fee_status='pending') +
		 (SELECT COALESCE(SUM(doctor_fee),0) FROM opd_visits WHERE tenant_id=$1 AND status='completed' AND doctor_fee_status='pending')
	`, tenantID).Scan(&stats.PendingDoctorFee)
	ss.db.DB.QueryRow(`
		SELECT COALESCE(SUM(amount), 0) FROM finance_transactions
		WHERE tenant_id = $1 AND type = 'expense' AND reference_type = 'doctor_fee_payout' AND transaction_date >= $2::date
	`, tenantID, monthStart).Scan(&stats.MonthDoctorFeePaid)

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
			SELECT COALESCE(SUM(amount), 0) FROM finance_transactions
			WHERE tenant_id = $1 AND type = 'income' AND transaction_date >= $2::date AND transaction_date < $3::date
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

type ClinicBranchStats struct {
	ClinicID       string `json:"clinicId"`
	ClinicName     string `json:"clinicName"`
	TodayTotal     int    `json:"todayTotal"`
	TodayCompleted int    `json:"todayCompleted"`
	TodayWaiting   int    `json:"todayWaiting"`
	MonthTotal     int    `json:"monthTotal"`
	MonthCompleted int    `json:"monthCompleted"`
	TotalPatients  int    `json:"totalPatients"`
	ActiveDoctors  int    `json:"activeDoctors"`
}

type DashboardStatsByClinic struct {
	Overall  *DashboardStats     `json:"overall"`
	Branches []ClinicBranchStats `json:"branches"`
}

func (ss *StatsService) GetDashboardStatsByClinic(tenantID string) (*DashboardStatsByClinic, error) {
	overall, err := ss.GetDashboardStats(tenantID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	today := now.Format("2006-01-02")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// Get all clinics for this tenant
	clinicRows, err := ss.db.DB.Query(`
		SELECT id::text, name FROM clinics WHERE tenant_id = $1::uuid AND is_active = true ORDER BY name ASC
	`, tenantID)
	if err != nil {
		return &DashboardStatsByClinic{Overall: overall, Branches: []ClinicBranchStats{}}, nil
	}
	defer clinicRows.Close()

	var branches []ClinicBranchStats
	for clinicRows.Next() {
		var b ClinicBranchStats
		if err := clinicRows.Scan(&b.ClinicID, &b.ClinicName); err != nil {
			continue
		}
		branches = append(branches, b)
	}

	// For each clinic, get stats
	for i := range branches {
		cid := branches[i].ClinicID

		// Today's appointment stats
		ss.db.DB.QueryRow(`
			SELECT COUNT(*),
				COUNT(*) FILTER (WHERE status = 'completed'),
				COUNT(*) FILTER (WHERE status IN ('scheduled', 'confirmed', 'arrived'))
			FROM appointments
			WHERE tenant_id = $1 AND appointment_date = $2 AND clinic_id = $3::uuid
		`, tenantID, today, cid).Scan(&branches[i].TodayTotal, &branches[i].TodayCompleted, &branches[i].TodayWaiting)

		// Month appointment stats
		ss.db.DB.QueryRow(`
			SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'completed')
			FROM appointments
			WHERE tenant_id = $1 AND appointment_date >= $2 AND clinic_id = $3::uuid
		`, tenantID, monthStart, cid).Scan(&branches[i].MonthTotal, &branches[i].MonthCompleted)

		// Patients via clinic_patients junction
		ss.db.DB.QueryRow(`
			SELECT COUNT(*) FROM clinic_patients WHERE clinic_id = $1::uuid
		`, cid).Scan(&branches[i].TotalPatients)

		// Doctors via clinic_doctors junction
		ss.db.DB.QueryRow(`
			SELECT COUNT(*) FROM clinic_doctors WHERE clinic_id = $1::uuid
		`, cid).Scan(&branches[i].ActiveDoctors)
	}

	if branches == nil {
		branches = []ClinicBranchStats{}
	}

	return &DashboardStatsByClinic{
		Overall:  overall,
		Branches: branches,
	}, nil
}
