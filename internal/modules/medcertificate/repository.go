package medcertificate

import (
	"fmt"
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

func (r *Repository) Create(mc *MedicalCertificate) error {
	mc.ID = uuid.New().String()
	mc.CreatedAt = time.Now()
	mc.UpdatedAt = time.Now()

	query := `
		INSERT INTO medical_certificates (id, tenant_id, patient_id, doctor_id, visit_id, certificate_number,
			patient_name, patient_id_card, patient_dob, patient_age, patient_gender, patient_phone,
			doctor_name, doctor_license_no, diagnosis, doctor_opinion, chief_complaint,
			can_work, rest_days, rest_start_date, rest_end_date, other_advice, purpose, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26)
	`

	_, err := r.db.DB.Exec(query,
		mc.ID, mc.TenantID, mc.PatientID, mc.DoctorID, mc.VisitID, mc.CertificateNumber,
		mc.PatientName, mc.PatientIDCard, mc.PatientDOB, mc.PatientAge, mc.PatientGender, mc.PatientPhone,
		mc.DoctorName, mc.DoctorLicenseNo, mc.Diagnosis, mc.DoctorOpinion, mc.ChiefComplaint,
		mc.CanWork, mc.RestDays, mc.RestStartDate, mc.RestEndDate, mc.OtherAdvice, mc.Purpose, mc.Status, mc.CreatedAt, mc.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*MedicalCertificate, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), certificate_number,
			COALESCE(patient_name,''), COALESCE(patient_id_card,''), COALESCE(patient_dob,''), patient_age, COALESCE(patient_gender,''), COALESCE(patient_phone,''),
			COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(diagnosis,''), COALESCE(doctor_opinion,''), COALESCE(chief_complaint,''),
			can_work, rest_days, COALESCE(rest_start_date,''), COALESCE(rest_end_date,''), COALESCE(other_advice,''), COALESCE(purpose,''), COALESCE(status,'draft'), created_at, updated_at
		FROM medical_certificates
		WHERE id = $1
	`

	mc := &MedicalCertificate{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&mc.ID, &mc.TenantID, &mc.PatientID, &mc.DoctorID, &mc.VisitID, &mc.CertificateNumber,
		&mc.PatientName, &mc.PatientIDCard, &mc.PatientDOB, &mc.PatientAge, &mc.PatientGender, &mc.PatientPhone,
		&mc.DoctorName, &mc.DoctorLicenseNo, &mc.Diagnosis, &mc.DoctorOpinion, &mc.ChiefComplaint,
		&mc.CanWork, &mc.RestDays, &mc.RestStartDate, &mc.RestEndDate, &mc.OtherAdvice, &mc.Purpose, &mc.Status, &mc.CreatedAt, &mc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return mc, nil
}

func (r *Repository) List(tenantID string) ([]*MedicalCertificate, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), certificate_number,
			COALESCE(patient_name,''), COALESCE(patient_id_card,''), COALESCE(patient_dob,''), patient_age, COALESCE(patient_gender,''), COALESCE(patient_phone,''),
			COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(diagnosis,''), COALESCE(doctor_opinion,''), COALESCE(chief_complaint,''),
			can_work, rest_days, COALESCE(rest_start_date,''), COALESCE(rest_end_date,''), COALESCE(other_advice,''), COALESCE(purpose,''), COALESCE(status,'draft'), created_at, updated_at
		FROM medical_certificates
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*MedicalCertificate
	for rows.Next() {
		mc := &MedicalCertificate{}
		if err := rows.Scan(
			&mc.ID, &mc.TenantID, &mc.PatientID, &mc.DoctorID, &mc.VisitID, &mc.CertificateNumber,
			&mc.PatientName, &mc.PatientIDCard, &mc.PatientDOB, &mc.PatientAge, &mc.PatientGender, &mc.PatientPhone,
			&mc.DoctorName, &mc.DoctorLicenseNo, &mc.Diagnosis, &mc.DoctorOpinion, &mc.ChiefComplaint,
			&mc.CanWork, &mc.RestDays, &mc.RestStartDate, &mc.RestEndDate, &mc.OtherAdvice, &mc.Purpose, &mc.Status, &mc.CreatedAt, &mc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, mc)
	}
	return results, nil
}

func (r *Repository) ListByPatient(tenantID, patientID string) ([]*MedicalCertificate, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), certificate_number,
			COALESCE(patient_name,''), COALESCE(patient_id_card,''), COALESCE(patient_dob,''), patient_age, COALESCE(patient_gender,''), COALESCE(patient_phone,''),
			COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(diagnosis,''), COALESCE(doctor_opinion,''), COALESCE(chief_complaint,''),
			can_work, rest_days, COALESCE(rest_start_date,''), COALESCE(rest_end_date,''), COALESCE(other_advice,''), COALESCE(purpose,''), COALESCE(status,'draft'), created_at, updated_at
		FROM medical_certificates
		WHERE tenant_id = $1 AND patient_id = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*MedicalCertificate
	for rows.Next() {
		mc := &MedicalCertificate{}
		if err := rows.Scan(
			&mc.ID, &mc.TenantID, &mc.PatientID, &mc.DoctorID, &mc.VisitID, &mc.CertificateNumber,
			&mc.PatientName, &mc.PatientIDCard, &mc.PatientDOB, &mc.PatientAge, &mc.PatientGender, &mc.PatientPhone,
			&mc.DoctorName, &mc.DoctorLicenseNo, &mc.Diagnosis, &mc.DoctorOpinion, &mc.ChiefComplaint,
			&mc.CanWork, &mc.RestDays, &mc.RestStartDate, &mc.RestEndDate, &mc.OtherAdvice, &mc.Purpose, &mc.Status, &mc.CreatedAt, &mc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, mc)
	}
	return results, nil
}

func (r *Repository) CountByDate(tenantID string, datePrefix string) (int, error) {
	query := `SELECT COUNT(*) FROM medical_certificates WHERE tenant_id = $1 AND certificate_number LIKE $2`
	var count int
	err := r.db.DB.QueryRow(query, tenantID, datePrefix+"%").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Repository) Delete(id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM medical_certificates WHERE id = $1`, id)
	return err
}

func (r *Repository) EnsureTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS medical_certificates (
			id VARCHAR(36) PRIMARY KEY,
			tenant_id VARCHAR(36) NOT NULL,
			patient_id VARCHAR(36) NOT NULL,
			doctor_id VARCHAR(36) NOT NULL,
			visit_id VARCHAR(36) DEFAULT '',
			certificate_number VARCHAR(50) NOT NULL,
			patient_name VARCHAR(255) DEFAULT '',
			patient_id_card VARCHAR(20) DEFAULT '',
			patient_dob VARCHAR(20) DEFAULT '',
			patient_age INT DEFAULT 0,
			patient_gender VARCHAR(10) DEFAULT '',
			patient_phone VARCHAR(20) DEFAULT '',
			doctor_name VARCHAR(255) DEFAULT '',
			doctor_license_no VARCHAR(50) DEFAULT '',
			diagnosis TEXT DEFAULT '',
			doctor_opinion TEXT DEFAULT '',
			chief_complaint TEXT DEFAULT '',
			can_work BOOLEAN DEFAULT true,
			rest_days INT DEFAULT 0,
			rest_start_date VARCHAR(20) DEFAULT '',
			rest_end_date VARCHAR(20) DEFAULT '',
			other_advice TEXT DEFAULT '',
			purpose TEXT DEFAULT '',
			status VARCHAR(20) DEFAULT 'draft',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`
	_, err := r.db.DB.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create medical_certificates table: %w", err)
	}
	return nil
}
