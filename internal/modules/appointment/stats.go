package appointment

import (
	"log"
	"sync"
	"time"

	"github.com/lib/pq"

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

// GetDashboardStats runs its independent queries concurrently and groups the
// 6-month history into one query per table: the DB is remote, so the old ~45
// sequential round trips dominated the page load.
func (ss *StatsService) GetDashboardStats(tenantID string) (*DashboardStats, error) {
	stats := &DashboardStats{}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	rangeStart := monthStart.AddDate(0, -5, 0)
	rangeEnd := monthStart.AddDate(0, 1, 0)

	// Month buckets, oldest first
	stats.Monthly = make([]MonthlyStats, 6)
	monthIdx := make(map[string]int, 6)
	for i := 0; i < 6; i++ {
		label := rangeStart.AddDate(0, i, 0).Format("2006-01")
		stats.Monthly[i] = MonthlyStats{Month: label}
		monthIdx[label] = i
	}

	var wg sync.WaitGroup
	run := func(fn func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn()
		}()
	}

	run(func() {
		ss.db.DB.QueryRow(`SELECT COUNT(*) FROM patients WHERE tenant_id = $1`, tenantID).Scan(&stats.TotalPatients)
	})
	run(func() {
		ss.db.DB.QueryRow(`SELECT COUNT(*) FROM doctors WHERE tenant_id = $1 AND is_active = true`, tenantID).Scan(&stats.ActiveDoctors)
	})

	// Revenue = money actually received, read from the same ERP ledger as /erp-dashboard
	run(func() {
		ss.db.DB.QueryRow(`
			SELECT COALESCE(SUM(amount), 0) FROM finance_transactions
			WHERE tenant_id = $1 AND type = 'income' AND transaction_date >= $2::date
		`, tenantID, todayStart).Scan(&stats.TodayRevenue)
	})
	run(func() {
		ss.db.DB.QueryRow(`
			SELECT COALESCE(SUM(amount), 0),
				COALESCE(SUM(CASE WHEN reference_type = 'course_purchase' THEN amount ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN reference_type = 'opd_visit' THEN amount ELSE 0 END), 0)
			FROM finance_transactions
			WHERE tenant_id = $1 AND type = 'income' AND transaction_date >= $2::date
		`, tenantID, monthStart).Scan(&stats.MonthRevenue, &stats.MonthCourseRevenue, &stats.MonthTreatmentRevenue)
		stats.MonthOtherRevenue = stats.MonthRevenue - stats.MonthCourseRevenue - stats.MonthTreatmentRevenue
	})
	run(func() {
		ss.db.DB.QueryRow(`
			SELECT
			 (SELECT COALESCE(SUM(doctor_fee),0) FROM course_usage_logs WHERE tenant_id=$1 AND fee_status='pending') +
			 (SELECT COALESCE(SUM(doctor_fee),0) FROM opd_visits WHERE tenant_id=$1 AND status='completed' AND doctor_fee_status='pending')
		`, tenantID).Scan(&stats.PendingDoctorFee)
	})
	run(func() {
		ss.db.DB.QueryRow(`
			SELECT COALESCE(SUM(amount), 0) FROM finance_transactions
			WHERE tenant_id = $1 AND type = 'expense' AND reference_type = 'doctor_fee_payout' AND transaction_date >= $2::date
		`, tenantID, monthStart).Scan(&stats.MonthDoctorFeePaid)
	})

	// 6-month history: one grouped query per table. Each goroutine writes
	// different fields of the same MonthlyStats slots, so no locking is needed.
	run(func() {
		rows, err := ss.db.DB.Query(`
			SELECT TO_CHAR(appointment_date, 'YYYY-MM'), COUNT(DISTINCT patient_id), COUNT(*),
				COUNT(*) FILTER (WHERE status = 'completed'), COUNT(*) FILTER (WHERE status = 'cancelled')
			FROM appointments
			WHERE tenant_id = $1 AND appointment_date >= $2 AND appointment_date < $3
			GROUP BY 1
		`, tenantID, rangeStart, rangeEnd)
		if err != nil {
			log.Printf("[Stats] query failed: %v", err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var label string
			var patients, total, completed, cancelled int
			if rows.Scan(&label, &patients, &total, &completed, &cancelled) != nil {
				continue
			}
			if i, ok := monthIdx[label]; ok {
				stats.Monthly[i].TotalPatients = patients
				stats.Monthly[i].TotalAppointments = total
				stats.Monthly[i].CompletedAppointments = completed
				stats.Monthly[i].CancelledAppointments = cancelled
			}
		}
	})
	run(func() {
		rows, err := ss.db.DB.Query(`
			SELECT TO_CHAR(created_at, 'YYYY-MM'), COUNT(*) FROM patients
			WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3
			GROUP BY 1
		`, tenantID, rangeStart, rangeEnd)
		if err != nil {
			log.Printf("[Stats] query failed: %v", err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var label string
			var n int
			if rows.Scan(&label, &n) == nil {
				if i, ok := monthIdx[label]; ok {
					stats.Monthly[i].NewPatients = n
				}
			}
		}
	})
	run(func() {
		rows, err := ss.db.DB.Query(`
			SELECT TO_CHAR(transaction_date, 'YYYY-MM'), COALESCE(SUM(amount), 0) FROM finance_transactions
			WHERE tenant_id = $1 AND type = 'income' AND transaction_date >= $2::date AND transaction_date < $3::date
			GROUP BY 1
		`, tenantID, rangeStart, rangeEnd)
		if err != nil {
			log.Printf("[Stats] query failed: %v", err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var label string
			var total float64
			if rows.Scan(&label, &total) == nil {
				if i, ok := monthIdx[label]; ok {
					stats.Monthly[i].TotalRevenue = total
				}
			}
		}
	})

	// Popular services (top 10 this month)
	stats.PopularServices = []PopularService{}
	run(func() {
		rows, err := ss.db.DB.Query(`
			SELECT COALESCE(cs.id::text, ''), COALESCE(cs.name, 'ไม่ระบุ'), COUNT(*) as cnt, COALESCE(SUM(cs.price), 0) as rev
			FROM appointments a
			LEFT JOIN clinic_services cs ON a.service_id = cs.id
			WHERE a.tenant_id = $1 AND a.appointment_date >= $2 AND a.status != 'cancelled'
			GROUP BY cs.id, cs.name
			ORDER BY cnt DESC
			LIMIT 10
		`, tenantID, monthStart)
		if err != nil {
			log.Printf("[Stats] query failed: %v", err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			ps := PopularService{}
			if rows.Scan(&ps.ServiceID, &ps.ServiceName, &ps.Count, &ps.Revenue) == nil {
				stats.PopularServices = append(stats.PopularServices, ps)
			}
		}
	})

	wg.Wait()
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
	// Overall stats and per-branch stats are independent: run them together.
	var overall *DashboardStats
	var overallErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		overall, overallErr = ss.GetDashboardStats(tenantID)
	}()

	branches := ss.branchStats(tenantID)

	<-done
	if overallErr != nil {
		return nil, overallErr
	}
	return &DashboardStatsByClinic{Overall: overall, Branches: branches}, nil
}

// branchStats fetches every active clinic's numbers with a fixed number of
// grouped queries (not 4 per clinic), run concurrently.
func (ss *StatsService) branchStats(tenantID string) []ClinicBranchStats {
	branches := []ClinicBranchStats{}

	now := time.Now()
	today := now.Format("2006-01-02")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	clinicRows, err := ss.db.DB.Query(`
		SELECT id::text, name FROM clinics WHERE tenant_id = $1::uuid AND is_active = true ORDER BY name ASC
	`, tenantID)
	if err != nil {
		return branches
	}
	defer clinicRows.Close()
	idx := map[string]int{}
	ids := []string{}
	for clinicRows.Next() {
		var b ClinicBranchStats
		if err := clinicRows.Scan(&b.ClinicID, &b.ClinicName); err != nil {
			continue
		}
		idx[b.ClinicID] = len(branches)
		ids = append(ids, b.ClinicID)
		branches = append(branches, b)
	}
	if len(branches) == 0 {
		return branches
	}

	var wg sync.WaitGroup
	run := func(fn func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn()
		}()
	}

	// Appointments: today's and this month's numbers per clinic in one query
	run(func() {
		rows, err := ss.db.DB.Query(`
			SELECT clinic_id::text,
				COUNT(*) FILTER (WHERE appointment_date = $2),
				COUNT(*) FILTER (WHERE appointment_date = $2 AND status = 'completed'),
				COUNT(*) FILTER (WHERE appointment_date = $2 AND status IN ('scheduled', 'confirmed', 'arrived')),
				COUNT(*),
				COUNT(*) FILTER (WHERE status = 'completed')
			FROM appointments
			WHERE tenant_id = $1 AND appointment_date >= $3 AND clinic_id = ANY($4::uuid[])
			GROUP BY clinic_id
		`, tenantID, today, monthStart, pq.Array(ids))
		if err != nil {
			log.Printf("[Stats] query failed: %v", err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var cid string
			var tt, tc, tw, mt, mc int
			if rows.Scan(&cid, &tt, &tc, &tw, &mt, &mc) != nil {
				continue
			}
			if i, ok := idx[cid]; ok {
				branches[i].TodayTotal, branches[i].TodayCompleted, branches[i].TodayWaiting = tt, tc, tw
				branches[i].MonthTotal, branches[i].MonthCompleted = mt, mc
			}
		}
	})
	run(func() {
		rows, err := ss.db.DB.Query(`SELECT clinic_id::text, COUNT(*) FROM clinic_patients WHERE clinic_id = ANY($1::uuid[]) GROUP BY clinic_id`, pq.Array(ids))
		if err != nil {
			log.Printf("[Stats] query failed: %v", err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var cid string
			var n int
			if rows.Scan(&cid, &n) == nil {
				if i, ok := idx[cid]; ok {
					branches[i].TotalPatients = n
				}
			}
		}
	})
	run(func() {
		rows, err := ss.db.DB.Query(`SELECT clinic_id::text, COUNT(*) FROM clinic_doctors WHERE clinic_id = ANY($1::uuid[]) GROUP BY clinic_id`, pq.Array(ids))
		if err != nil {
			log.Printf("[Stats] query failed: %v", err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var cid string
			var n int
			if rows.Scan(&cid, &n) == nil {
				if i, ok := idx[cid]; ok {
					branches[i].ActiveDoctors = n
				}
			}
		}
	})

	wg.Wait()
	return branches
}
