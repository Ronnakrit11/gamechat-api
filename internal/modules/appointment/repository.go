package appointment

import (
	"database/sql"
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

func (r *Repository) Create(a *Appointment) error {
	a.ID = uuid.New().String()
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()

	query := `
		INSERT INTO appointments (id, tenant_id, clinic_id, patient_id, doctor_id, service_id, conversation_id, booking_id, appointment_date, start_time, end_time, room, status, notes, is_walkin, queue_number, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, CASE WHEN $3='' THEN NULL ELSE $3::uuid END, CASE WHEN $4='' THEN NULL ELSE $4::uuid END, CASE WHEN $5='' THEN NULL ELSE $5::uuid END, CASE WHEN $6='' THEN NULL ELSE $6::uuid END, CASE WHEN $7='' THEN NULL ELSE $7::uuid END, CASE WHEN $8='' THEN NULL ELSE $8::uuid END, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`

	_, err := r.db.DB.Exec(query,
		a.ID, a.TenantID, a.ClinicID, a.PatientID, a.DoctorID, a.ServiceID, a.ConversationID, a.BookingID,
		a.AppointmentDate, a.StartTime, a.EndTime, a.Room, a.Status, a.Notes, a.IsWalkin, a.QueueNumber,
		a.CreatedAt, a.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Appointment, error) {
	query := `
		SELECT a.id, a.tenant_id, COALESCE(a.clinic_id::text, ''), COALESCE(a.patient_id::text, ''), COALESCE(a.doctor_id::text, ''), COALESCE(a.service_id::text, ''),
			COALESCE(a.conversation_id::text, ''), COALESCE(a.booking_id::text, ''), a.appointment_date::text, a.start_time, a.end_time,
			COALESCE(a.room, ''), a.status, COALESCE(a.notes, ''), a.is_walkin, a.queue_number,
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''), COALESCE(cs.name, ''),
			a.created_at, a.updated_at
		FROM appointments a
		LEFT JOIN patients p ON a.patient_id = p.id
		LEFT JOIN doctors d ON a.doctor_id = d.id
		LEFT JOIN clinic_services cs ON a.service_id = cs.id
		WHERE a.id = $1 AND a.tenant_id = $2
	`

	ap := &Appointment{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&ap.ID, &ap.TenantID, &ap.ClinicID, &ap.PatientID, &ap.DoctorID, &ap.ServiceID,
		&ap.ConversationID, &ap.BookingID, &ap.AppointmentDate, &ap.StartTime, &ap.EndTime,
		&ap.Room, &ap.Status, &ap.Notes, &ap.IsWalkin, &ap.QueueNumber,
		&ap.PatientName, &ap.DoctorName, &ap.ServiceName,
		&ap.CreatedAt, &ap.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return ap, nil
}

func (r *Repository) ListByDate(tenantID, date string) ([]*Appointment, error) {
	return r.ListByDateAndClinic(tenantID, date, "")
}

func (r *Repository) ListByDateAndClinic(tenantID, date, clinicID string) ([]*Appointment, error) {
	baseSelect := `
		SELECT a.id, a.tenant_id, COALESCE(a.clinic_id::text, ''), COALESCE(a.patient_id::text, ''), COALESCE(a.doctor_id::text, ''), COALESCE(a.service_id::text, ''),
			COALESCE(a.conversation_id::text, ''), COALESCE(a.booking_id::text, ''), a.appointment_date::text, a.start_time, a.end_time,
			COALESCE(a.room, ''), a.status, COALESCE(a.notes, ''), a.is_walkin, a.queue_number,
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''), COALESCE(cs.name, ''),
			a.created_at, a.updated_at
		FROM appointments a
		LEFT JOIN patients p ON a.patient_id = p.id
		LEFT JOIN doctors d ON a.doctor_id = d.id
		LEFT JOIN clinic_services cs ON a.service_id = cs.id
	`
	var rows *sql.Rows
	var err error
	if clinicID != "" {
		query := baseSelect + ` WHERE a.tenant_id = $1 AND a.appointment_date = $2 AND (a.clinic_id = $3::uuid OR a.clinic_id IS NULL) ORDER BY a.start_time ASC`
		rows, err = r.db.DB.Query(query, tenantID, date, clinicID)
	} else {
		query := baseSelect + ` WHERE a.tenant_id = $1 AND a.appointment_date = $2 ORDER BY a.start_time ASC`
		rows, err = r.db.DB.Query(query, tenantID, date)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var appointments []*Appointment
	for rows.Next() {
		ap := &Appointment{}
		if err := rows.Scan(
			&ap.ID, &ap.TenantID, &ap.ClinicID, &ap.PatientID, &ap.DoctorID, &ap.ServiceID,
			&ap.ConversationID, &ap.BookingID, &ap.AppointmentDate, &ap.StartTime, &ap.EndTime,
			&ap.Room, &ap.Status, &ap.Notes, &ap.IsWalkin, &ap.QueueNumber,
			&ap.PatientName, &ap.DoctorName, &ap.ServiceName,
			&ap.CreatedAt, &ap.UpdatedAt,
		); err != nil {
			return nil, err
		}
		appointments = append(appointments, ap)
	}
	return appointments, nil
}

func (r *Repository) ListByDateRange(tenantID, startDate, endDate string) ([]*Appointment, error) {
	query := `
		SELECT a.id, a.tenant_id, COALESCE(a.clinic_id::text, ''), COALESCE(a.patient_id::text, ''), COALESCE(a.doctor_id::text, ''), COALESCE(a.service_id::text, ''),
			COALESCE(a.conversation_id::text, ''), COALESCE(a.booking_id::text, ''), a.appointment_date::text, a.start_time, a.end_time,
			COALESCE(a.room, ''), a.status, COALESCE(a.notes, ''), a.is_walkin, a.queue_number,
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''), COALESCE(cs.name, ''),
			a.created_at, a.updated_at
		FROM appointments a
		LEFT JOIN patients p ON a.patient_id = p.id
		LEFT JOIN doctors d ON a.doctor_id = d.id
		LEFT JOIN clinic_services cs ON a.service_id = cs.id
		WHERE a.tenant_id = $1 AND a.appointment_date >= $2 AND a.appointment_date <= $3
		ORDER BY a.start_time ASC
	`
	rows, err := r.db.DB.Query(query, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var appointments []*Appointment
	for rows.Next() {
		ap := &Appointment{}
		if err := rows.Scan(
			&ap.ID, &ap.TenantID, &ap.ClinicID, &ap.PatientID, &ap.DoctorID, &ap.ServiceID,
			&ap.ConversationID, &ap.BookingID, &ap.AppointmentDate, &ap.StartTime, &ap.EndTime,
			&ap.Room, &ap.Status, &ap.Notes, &ap.IsWalkin, &ap.QueueNumber,
			&ap.PatientName, &ap.DoctorName, &ap.ServiceName,
			&ap.CreatedAt, &ap.UpdatedAt,
		); err != nil {
			return nil, err
		}
		appointments = append(appointments, ap)
	}
	return appointments, nil
}

func (r *Repository) ListByPatient(tenantID, patientID string) ([]*Appointment, error) {
	query := `
		SELECT a.id, a.tenant_id, COALESCE(a.clinic_id::text, ''), COALESCE(a.patient_id::text, ''), COALESCE(a.doctor_id::text, ''), COALESCE(a.service_id::text, ''),
			COALESCE(a.conversation_id::text, ''), COALESCE(a.booking_id::text, ''), a.appointment_date::text, a.start_time, a.end_time,
			COALESCE(a.room, ''), a.status, COALESCE(a.notes, ''), a.is_walkin, a.queue_number,
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''), COALESCE(cs.name, ''),
			a.created_at, a.updated_at
		FROM appointments a
		LEFT JOIN patients p ON a.patient_id = p.id
		LEFT JOIN doctors d ON a.doctor_id = d.id
		LEFT JOIN clinic_services cs ON a.service_id = cs.id
		WHERE a.tenant_id = $1 AND a.patient_id = $2
		ORDER BY a.start_time DESC
	`

	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var appointments []*Appointment
	for rows.Next() {
		ap := &Appointment{}
		if err := rows.Scan(
			&ap.ID, &ap.TenantID, &ap.ClinicID, &ap.PatientID, &ap.DoctorID, &ap.ServiceID,
			&ap.ConversationID, &ap.BookingID, &ap.AppointmentDate, &ap.StartTime, &ap.EndTime,
			&ap.Room, &ap.Status, &ap.Notes, &ap.IsWalkin, &ap.QueueNumber,
			&ap.PatientName, &ap.DoctorName, &ap.ServiceName,
			&ap.CreatedAt, &ap.UpdatedAt,
		); err != nil {
			return nil, err
		}
		appointments = append(appointments, ap)
	}
	return appointments, nil
}

func (r *Repository) UpdateStatus(tenantID, id, status string) error {
	query := `UPDATE appointments SET status = $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, status, time.Now(), id, tenantID)
	return err
}

func (r *Repository) Update(a *Appointment) error {
	a.UpdatedAt = time.Now()

	query := `
		UPDATE appointments
		SET clinic_id = CASE WHEN $1='' THEN NULL ELSE $1::uuid END, patient_id = CASE WHEN $2='' THEN NULL ELSE $2::uuid END, doctor_id = CASE WHEN $3='' THEN NULL ELSE $3::uuid END, service_id = CASE WHEN $4='' THEN NULL ELSE $4::uuid END,
			appointment_date = $5, start_time = $6, end_time = $7, room = $8, status = $9, notes = $10,
			is_walkin = $11, queue_number = $12, updated_at = $13
		WHERE id = $14 AND tenant_id = $15
	`

	_, err := r.db.DB.Exec(query,
		a.ClinicID, a.PatientID, a.DoctorID, a.ServiceID,
		a.AppointmentDate, a.StartTime, a.EndTime, a.Room, a.Status, a.Notes,
		a.IsWalkin, a.QueueNumber, a.UpdatedAt, a.ID, a.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM appointments WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) GetNextQueueNumber(tenantID, date string) (int, error) {
	query := `SELECT COALESCE(MAX(queue_number), 0) + 1 FROM appointments WHERE tenant_id = $1 AND appointment_date = $2`
	var num int
	err := r.db.DB.QueryRow(query, tenantID, date).Scan(&num)
	return num, err
}

func (r *Repository) GetTodayStats(tenantID, clinicID string) (total int, completed int, waiting int, err error) {
	today := time.Now().Format("2006-01-02")
	if clinicID != "" {
		query := `
			SELECT
				COUNT(*),
				COUNT(*) FILTER (WHERE status = 'completed'),
				COUNT(*) FILTER (WHERE status IN ('scheduled', 'confirmed', 'arrived'))
			FROM appointments
			WHERE tenant_id = $1 AND appointment_date = $2 AND (clinic_id = $3::uuid OR clinic_id IS NULL)
		`
		err = r.db.DB.QueryRow(query, tenantID, today, clinicID).Scan(&total, &completed, &waiting)
	} else {
		query := `
			SELECT
				COUNT(*),
				COUNT(*) FILTER (WHERE status = 'completed'),
				COUNT(*) FILTER (WHERE status IN ('scheduled', 'confirmed', 'arrived'))
			FROM appointments
			WHERE tenant_id = $1 AND appointment_date = $2
		`
		err = r.db.DB.QueryRow(query, tenantID, today).Scan(&total, &completed, &waiting)
	}
	return
}
