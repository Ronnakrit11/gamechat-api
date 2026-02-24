package spabooking

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(b *SpaBooking) error {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Check therapist availability inside transaction
	if b.TherapistID != "" {
		avail, err := r.checkTherapistAvailabilityTx(tx, b.TherapistID, b.StartTime, b.EndTime, "")
		if err != nil {
			return fmt.Errorf("failed to check therapist availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("therapist is not available at this time")
		}
	}

	// Check room availability inside transaction
	if b.RoomID != "" {
		avail, err := r.checkRoomAvailabilityTx(tx, b.RoomID, b.StartTime, b.EndTime, "")
		if err != nil {
			return fmt.Errorf("failed to check room availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("room is not available at this time")
		}
	}

	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()

	query := `
		INSERT INTO spa_bookings (id, tenant_id, branch_id, customer_name, customer_phone, conversation_id, service_id, therapist_id, room_id,
			booking_date, start_time, end_time, status, notes, is_walkin, queue_number, google_event_id, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, CASE WHEN $3='' THEN NULL ELSE $3::uuid END, $4, $5,
			CASE WHEN $6='' THEN NULL ELSE $6::uuid END,
			CASE WHEN $7='' THEN NULL ELSE $7::uuid END,
			CASE WHEN $8='' THEN NULL ELSE $8::uuid END,
			CASE WHEN $9='' THEN NULL ELSE $9::uuid END,
			$10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
	`
	_, err = tx.Exec(query,
		b.ID, b.TenantID, b.BranchID, b.CustomerName, b.CustomerPhone, b.ConversationID, b.ServiceID, b.TherapistID, b.RoomID,
		b.BookingDate, b.StartTime, b.EndTime, b.Status, b.Notes, b.IsWalkin, b.QueueNumber, b.GoogleEventID,
		b.CreatedAt, b.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert booking: %w", err)
	}

	return tx.Commit()
}

// CreateWithQueueNumber atomically checks availability, assigns a queue number, and creates the booking in a single transaction.
func (r *Repository) CreateWithQueueNumber(b *SpaBooking) error {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Check therapist availability inside transaction
	if b.TherapistID != "" {
		avail, err := r.checkTherapistAvailabilityTx(tx, b.TherapistID, b.StartTime, b.EndTime, "")
		if err != nil {
			return fmt.Errorf("failed to check therapist availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("therapist is not available at this time")
		}
	}

	// Check room availability inside transaction
	if b.RoomID != "" {
		avail, err := r.checkRoomAvailabilityTx(tx, b.RoomID, b.StartTime, b.EndTime, "")
		if err != nil {
			return fmt.Errorf("failed to check room availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("room is not available at this time")
		}
	}

	// Lock and get next queue number within the transaction
	var queueNum int
	err = tx.QueryRow(
		`SELECT COALESCE(MAX(queue_number), 0) + 1 FROM spa_bookings WHERE tenant_id = $1 AND booking_date = $2 FOR UPDATE`,
		b.TenantID, b.BookingDate,
	).Scan(&queueNum)
	if err != nil {
		return fmt.Errorf("failed to get queue number: %w", err)
	}
	b.QueueNumber = queueNum

	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()

	query := `
		INSERT INTO spa_bookings (id, tenant_id, branch_id, customer_name, customer_phone, conversation_id, service_id, therapist_id, room_id,
			booking_date, start_time, end_time, status, notes, is_walkin, queue_number, google_event_id, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, CASE WHEN $3='' THEN NULL ELSE $3::uuid END, $4, $5,
			CASE WHEN $6='' THEN NULL ELSE $6::uuid END,
			CASE WHEN $7='' THEN NULL ELSE $7::uuid END,
			CASE WHEN $8='' THEN NULL ELSE $8::uuid END,
			CASE WHEN $9='' THEN NULL ELSE $9::uuid END,
			$10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
	`
	_, err = tx.Exec(query,
		b.ID, b.TenantID, b.BranchID, b.CustomerName, b.CustomerPhone, b.ConversationID, b.ServiceID, b.TherapistID, b.RoomID,
		b.BookingDate, b.StartTime, b.EndTime, b.Status, b.Notes, b.IsWalkin, b.QueueNumber, b.GoogleEventID,
		b.CreatedAt, b.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert booking: %w", err)
	}

	return tx.Commit()
}

func (r *Repository) scanBooking(scanner interface{ Scan(...interface{}) error }) (*SpaBooking, error) {
	b := &SpaBooking{}
	err := scanner.Scan(
		&b.ID, &b.TenantID, &b.BranchID, &b.CustomerName, &b.CustomerPhone,
		&b.ConversationID, &b.ServiceID, &b.TherapistID, &b.RoomID,
		&b.BookingDate, &b.StartTime, &b.EndTime, &b.Status, &b.Notes,
		&b.IsWalkin, &b.QueueNumber, &b.GoogleEventID,
		&b.ServiceName, &b.TherapistName, &b.RoomName,
		&b.CreatedAt, &b.UpdatedAt,
	)
	return b, err
}

const selectBookingQuery = `
	SELECT b.id, b.tenant_id, COALESCE(b.branch_id::text,''), b.customer_name, COALESCE(b.customer_phone,''),
		COALESCE(b.conversation_id::text,''), COALESCE(b.service_id::text,''), COALESCE(b.therapist_id::text,''), COALESCE(b.room_id::text,''),
		b.booking_date::text, b.start_time, b.end_time, b.status, COALESCE(b.notes,''),
		b.is_walkin, b.queue_number, COALESCE(b.google_event_id,''),
		COALESCE(ss.name,''), COALESCE(t.name,''), COALESCE(sr.name,''),
		b.created_at, b.updated_at
	FROM spa_bookings b
	LEFT JOIN spa_services ss ON b.service_id = ss.id
	LEFT JOIN therapists t ON b.therapist_id = t.id
	LEFT JOIN spa_rooms sr ON b.room_id = sr.id
`

func (r *Repository) GetByID(tenantID, id string) (*SpaBooking, error) {
	query := selectBookingQuery + ` WHERE b.id = $1 AND b.tenant_id = $2`
	return r.scanBooking(r.db.DB.QueryRow(query, id, tenantID))
}

func (r *Repository) ListByDate(tenantID, date string) ([]*SpaBooking, error) {
	return r.ListByDateAndBranch(tenantID, date, "")
}

func (r *Repository) ListByDateAndBranch(tenantID, date, branchID string) ([]*SpaBooking, error) {
	var rows *sql.Rows
	var err error
	if branchID != "" {
		query := selectBookingQuery + ` WHERE b.tenant_id = $1 AND b.booking_date = $2 AND b.branch_id = $3::uuid ORDER BY b.start_time ASC`
		rows, err = r.db.DB.Query(query, tenantID, date, branchID)
	} else {
		query := selectBookingQuery + ` WHERE b.tenant_id = $1 AND b.booking_date = $2 ORDER BY b.start_time ASC`
		rows, err = r.db.DB.Query(query, tenantID, date)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*SpaBooking
	for rows.Next() {
		b, err := r.scanBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, nil
}

func (r *Repository) ListByDateRange(tenantID, startDate, endDate string) ([]*SpaBooking, error) {
	query := selectBookingQuery + ` WHERE b.tenant_id = $1 AND b.booking_date >= $2 AND b.booking_date <= $3 ORDER BY b.start_time ASC`
	rows, err := r.db.DB.Query(query, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*SpaBooking
	for rows.Next() {
		b, err := r.scanBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, nil
}

func (r *Repository) ListByConversation(tenantID, conversationID string) ([]*SpaBooking, error) {
	query := selectBookingQuery + ` WHERE b.tenant_id = $1 AND b.conversation_id = $2::uuid ORDER BY b.start_time DESC`
	rows, err := r.db.DB.Query(query, tenantID, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*SpaBooking
	for rows.Next() {
		b, err := r.scanBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, nil
}

func (r *Repository) UpdateStatus(tenantID, id, status string) error {
	query := `UPDATE spa_bookings SET status = $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, status, time.Now(), id, tenantID)
	return err
}

func (r *Repository) Update(b *SpaBooking) error {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Check therapist availability inside transaction (exclude current booking)
	if b.TherapistID != "" {
		avail, err := r.checkTherapistAvailabilityTx(tx, b.TherapistID, b.StartTime, b.EndTime, b.ID)
		if err != nil {
			return fmt.Errorf("failed to check therapist availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("therapist is not available at this time")
		}
	}

	// Check room availability inside transaction (exclude current booking)
	if b.RoomID != "" {
		avail, err := r.checkRoomAvailabilityTx(tx, b.RoomID, b.StartTime, b.EndTime, b.ID)
		if err != nil {
			return fmt.Errorf("failed to check room availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("room is not available at this time")
		}
	}

	b.UpdatedAt = time.Now()
	query := `
		UPDATE spa_bookings
		SET customer_name=$1, customer_phone=$2,
			service_id=CASE WHEN $3='' THEN NULL ELSE $3::uuid END,
			therapist_id=CASE WHEN $4='' THEN NULL ELSE $4::uuid END,
			room_id=CASE WHEN $5='' THEN NULL ELSE $5::uuid END,
			booking_date=$6, start_time=$7, end_time=$8, status=$9, notes=$10, updated_at=$11
		WHERE id=$12 AND tenant_id=$13
	`
	_, err = tx.Exec(query,
		b.CustomerName, b.CustomerPhone, b.ServiceID, b.TherapistID, b.RoomID,
		b.BookingDate, b.StartTime, b.EndTime, b.Status, b.Notes, b.UpdatedAt, b.ID, b.TenantID,
	)
	if err != nil {
		return fmt.Errorf("failed to update booking: %w", err)
	}

	return tx.Commit()
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM spa_bookings WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

func (r *Repository) GetNextQueueNumber(tenantID, date string) (int, error) {
	var num int
	err := r.db.DB.QueryRow(
		`SELECT COALESCE(MAX(queue_number), 0) + 1 FROM spa_bookings WHERE tenant_id = $1 AND booking_date = $2`,
		tenantID, date,
	).Scan(&num)
	return num, err
}

func (r *Repository) CheckTherapistAvailability(therapistID string, startTime, endTime time.Time, excludeBookingID string) (bool, error) {
	query := `
		SELECT COUNT(*) FROM spa_bookings
		WHERE therapist_id = $1::uuid AND status NOT IN ('cancelled','completed','paid')
		  AND start_time < $2 AND end_time > $3
		  AND (NULLIF($4, '') IS NULL OR id != $4::uuid)
	`
	var count int
	err := r.db.DB.QueryRow(query, therapistID, endTime, startTime, excludeBookingID).Scan(&count)
	return count == 0, err
}

func (r *Repository) checkTherapistAvailabilityTx(tx *sql.Tx, therapistID string, startTime, endTime time.Time, excludeBookingID string) (bool, error) {
	query := `
		SELECT COUNT(*) FROM spa_bookings
		WHERE therapist_id = $1::uuid AND status NOT IN ('cancelled','completed','paid')
		  AND start_time < $2 AND end_time > $3
		  AND (NULLIF($4, '') IS NULL OR id != $4::uuid)
	`
	var count int
	err := tx.QueryRow(query, therapistID, endTime, startTime, excludeBookingID).Scan(&count)
	return count == 0, err
}

func (r *Repository) CheckRoomAvailability(roomID string, startTime, endTime time.Time, excludeBookingID string) (bool, error) {
	query := `
		SELECT COUNT(*) FROM spa_bookings
		WHERE room_id = $1::uuid AND status NOT IN ('cancelled','completed','paid')
		  AND start_time < $2 AND end_time > $3
		  AND (NULLIF($4, '') IS NULL OR id != $4::uuid)
	`
	var count int
	err := r.db.DB.QueryRow(query, roomID, endTime, startTime, excludeBookingID).Scan(&count)
	return count == 0, err
}

func (r *Repository) checkRoomAvailabilityTx(tx *sql.Tx, roomID string, startTime, endTime time.Time, excludeBookingID string) (bool, error) {
	query := `
		SELECT COUNT(*) FROM spa_bookings
		WHERE room_id = $1::uuid AND status NOT IN ('cancelled','completed','paid')
		  AND start_time < $2 AND end_time > $3
		  AND (NULLIF($4, '') IS NULL OR id != $4::uuid)
	`
	var count int
	err := tx.QueryRow(query, roomID, endTime, startTime, excludeBookingID).Scan(&count)
	return count == 0, err
}

func (r *Repository) GetTodayStats(tenantID string) (total int, completed int, waiting int, err error) {
	today := time.Now().Format("2006-01-02")
	query := `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE status IN ('completed','paid')),
			COUNT(*) FILTER (WHERE status IN ('booked','confirmed','arrived'))
		FROM spa_bookings
		WHERE tenant_id = $1 AND booking_date = $2
	`
	err = r.db.DB.QueryRow(query, tenantID, today).Scan(&total, &completed, &waiting)
	return
}

type DashboardStats struct {
	TodayBookings    int     `json:"todayBookings"`
	TodayCompleted   int     `json:"todayCompleted"`
	TodayWaiting     int     `json:"todayWaiting"`
	TodayRevenue     float64 `json:"todayRevenue"`
	MonthRevenue     float64 `json:"monthRevenue"`
	MonthBookings    int     `json:"monthBookings"`
	ActiveTherapists int     `json:"activeTherapists"`
	ActiveRooms      int     `json:"activeRooms"`
	ActivePackages   int     `json:"activePackages"`
	AvgRating        float64 `json:"avgRating"`
	TotalReviews     int     `json:"totalReviews"`
}

func (r *Repository) GetDashboardStats(tenantID string) (*DashboardStats, error) {
	s := &DashboardStats{}
	today := time.Now().Format("2006-01-02")
	month := time.Now().Format("2006-01")

	var firstErr error
	logQueryErr := func(label string, err error) {
		if err != nil && err != sql.ErrNoRows {
			log.Printf("[SpaDashboard] %s query error: %v", label, err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	// Today bookings
	logQueryErr("TodayBookings", r.db.DB.QueryRow(`
		SELECT COUNT(*), COUNT(*) FILTER (WHERE status IN ('completed','paid')), COUNT(*) FILTER (WHERE status IN ('booked','confirmed','arrived'))
		FROM spa_bookings WHERE tenant_id=$1 AND booking_date=$2
	`, tenantID, today).Scan(&s.TodayBookings, &s.TodayCompleted, &s.TodayWaiting))

	// Today revenue
	logQueryErr("TodayRevenue", r.db.DB.QueryRow(`
		SELECT COALESCE(SUM(total),0) FROM spa_billing WHERE tenant_id=$1 AND status='paid' AND created_at::date = $2::date
	`, tenantID, today).Scan(&s.TodayRevenue))

	// Month revenue + bookings
	logQueryErr("MonthRevenue", r.db.DB.QueryRow(`
		SELECT COALESCE(SUM(total),0) FROM spa_billing WHERE tenant_id=$1 AND status='paid' AND to_char(created_at,'YYYY-MM')=$2
	`, tenantID, month).Scan(&s.MonthRevenue))

	logQueryErr("MonthBookings", r.db.DB.QueryRow(`
		SELECT COUNT(*) FROM spa_bookings WHERE tenant_id=$1 AND to_char(booking_date::date,'YYYY-MM')=$2
	`, tenantID, month).Scan(&s.MonthBookings))

	// Active counts
	logQueryErr("ActiveTherapists", r.db.DB.QueryRow(`SELECT COUNT(*) FROM therapists WHERE tenant_id=$1 AND is_active=true`, tenantID).Scan(&s.ActiveTherapists))
	logQueryErr("ActiveRooms", r.db.DB.QueryRow(`SELECT COUNT(*) FROM spa_rooms WHERE tenant_id=$1 AND is_active=true`, tenantID).Scan(&s.ActiveRooms))
	logQueryErr("ActivePackages", r.db.DB.QueryRow(`SELECT COUNT(*) FROM spa_member_packages WHERE tenant_id=$1 AND status='active'`, tenantID).Scan(&s.ActivePackages))

	// Reviews
	logQueryErr("Reviews", r.db.DB.QueryRow(`SELECT COALESCE(AVG(rating),0), COUNT(*) FROM spa_reviews WHERE tenant_id=$1`, tenantID).Scan(&s.AvgRating, &s.TotalReviews))

	return s, firstErr
}

type PopularService struct {
	ServiceName string  `json:"serviceName"`
	Count       int     `json:"count"`
	Revenue     float64 `json:"revenue"`
}

func (r *Repository) GetPopularServices(tenantID string) ([]PopularService, error) {
	month := time.Now().Format("2006-01")
	query := `
		SELECT COALESCE(ss.name,'ไม่ระบุ'), COUNT(*),
			COALESCE((
				SELECT SUM(bi.total) FROM spa_billing_items bi
				JOIN spa_billing sb ON bi.billing_id = sb.id
				WHERE sb.tenant_id = b.tenant_id AND sb.status = 'paid'
				  AND to_char(sb.created_at,'YYYY-MM') = $2
				  AND bi.name = ss.name
			), 0)
		FROM spa_bookings b
		LEFT JOIN spa_services ss ON b.service_id = ss.id
		WHERE b.tenant_id=$1 AND to_char(b.booking_date::date,'YYYY-MM')=$2 AND b.status NOT IN ('cancelled','no_show')
		GROUP BY ss.name, b.tenant_id ORDER BY COUNT(*) DESC LIMIT 5
	`
	rows, err := r.db.DB.Query(query, tenantID, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []PopularService
	for rows.Next() {
		var s PopularService
		if err := rows.Scan(&s.ServiceName, &s.Count, &s.Revenue); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, nil
}

type TopTherapist struct {
	TherapistName string  `json:"therapistName"`
	Count         int     `json:"count"`
	AvgRating     float64 `json:"avgRating"`
}

func (r *Repository) GetTopTherapists(tenantID string) ([]TopTherapist, error) {
	month := time.Now().Format("2006-01")
	query := `
		SELECT COALESCE(t.name,'ไม่ระบุ'), COUNT(*),
			COALESCE((SELECT AVG(rating) FROM spa_reviews WHERE therapist_id=t.id), 0)
		FROM spa_bookings b
		LEFT JOIN therapists t ON b.therapist_id = t.id
		WHERE b.tenant_id=$1 AND to_char(b.booking_date::date,'YYYY-MM')=$2 AND b.status NOT IN ('cancelled','no_show')
		AND b.therapist_id IS NOT NULL
		GROUP BY t.id, t.name ORDER BY COUNT(*) DESC LIMIT 5
	`
	rows, err := r.db.DB.Query(query, tenantID, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var therapists []TopTherapist
	for rows.Next() {
		var t TopTherapist
		if err := rows.Scan(&t.TherapistName, &t.Count, &t.AvgRating); err != nil {
			return nil, err
		}
		therapists = append(therapists, t)
	}
	return therapists, nil
}
