package spabooking

import (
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
	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()

	query := `
		INSERT INTO spa_bookings (id, tenant_id, customer_name, customer_phone, conversation_id, service_id, therapist_id, room_id,
			booking_date, start_time, end_time, status, notes, is_walkin, queue_number, google_event_id, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4,
			CASE WHEN $5='' THEN NULL ELSE $5::uuid END,
			CASE WHEN $6='' THEN NULL ELSE $6::uuid END,
			CASE WHEN $7='' THEN NULL ELSE $7::uuid END,
			CASE WHEN $8='' THEN NULL ELSE $8::uuid END,
			$9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`
	_, err := r.db.DB.Exec(query,
		b.ID, b.TenantID, b.CustomerName, b.CustomerPhone, b.ConversationID, b.ServiceID, b.TherapistID, b.RoomID,
		b.BookingDate, b.StartTime, b.EndTime, b.Status, b.Notes, b.IsWalkin, b.QueueNumber, b.GoogleEventID,
		b.CreatedAt, b.UpdatedAt,
	)
	return err
}

func (r *Repository) scanBooking(scanner interface{ Scan(...interface{}) error }) (*SpaBooking, error) {
	b := &SpaBooking{}
	err := scanner.Scan(
		&b.ID, &b.TenantID, &b.CustomerName, &b.CustomerPhone,
		&b.ConversationID, &b.ServiceID, &b.TherapistID, &b.RoomID,
		&b.BookingDate, &b.StartTime, &b.EndTime, &b.Status, &b.Notes,
		&b.IsWalkin, &b.QueueNumber, &b.GoogleEventID,
		&b.ServiceName, &b.TherapistName, &b.RoomName,
		&b.CreatedAt, &b.UpdatedAt,
	)
	return b, err
}

const selectBookingQuery = `
	SELECT b.id, b.tenant_id, b.customer_name, COALESCE(b.customer_phone,''),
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
	query := selectBookingQuery + ` WHERE b.tenant_id = $1 AND b.booking_date = $2 ORDER BY b.start_time ASC`
	rows, err := r.db.DB.Query(query, tenantID, date)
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
	_, err := r.db.DB.Exec(query,
		b.CustomerName, b.CustomerPhone, b.ServiceID, b.TherapistID, b.RoomID,
		b.BookingDate, b.StartTime, b.EndTime, b.Status, b.Notes, b.UpdatedAt, b.ID, b.TenantID,
	)
	return err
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
		WHERE therapist_id = $1::uuid AND status NOT IN ('cancelled','completed')
		  AND start_time < $2 AND end_time > $3
		  AND ($4 = '' OR id != $4::uuid)
	`
	var count int
	err := r.db.DB.QueryRow(query, therapistID, endTime, startTime, excludeBookingID).Scan(&count)
	return count == 0, err
}

func (r *Repository) CheckRoomAvailability(roomID string, startTime, endTime time.Time, excludeBookingID string) (bool, error) {
	query := `
		SELECT COUNT(*) FROM spa_bookings
		WHERE room_id = $1::uuid AND status NOT IN ('cancelled','completed')
		  AND start_time < $2 AND end_time > $3
		  AND ($4 = '' OR id != $4::uuid)
	`
	var count int
	err := r.db.DB.QueryRow(query, roomID, endTime, startTime, excludeBookingID).Scan(&count)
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
