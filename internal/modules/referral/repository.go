package referral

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

func (r *Repository) Create(ref *Referral) error {
	ref.ID = uuid.New().String()
	ref.CreatedAt = time.Now()
	ref.UpdatedAt = time.Now()

	query := `
		INSERT INTO referrals (id, tenant_id, patient_id, doctor_id, visit_id, referral_number,
			patient_name, patient_age, patient_gender, patient_address, patient_phone, insurance_info,
			refer_to_hospital, chief_complaint, present_illness, chronic_diseases, allergies,
			key_findings, treatment_given, referral_reason, attachments,
			doctor_name, doctor_license_no, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26)
	`

	_, err := r.db.DB.Exec(query,
		ref.ID, ref.TenantID, ref.PatientID, ref.DoctorID, ref.VisitID, ref.ReferralNumber,
		ref.PatientName, ref.PatientAge, ref.PatientGender, ref.PatientAddress, ref.PatientPhone, ref.InsuranceInfo,
		ref.ReferToHospital, ref.ChiefComplaint, ref.PresentIllness, ref.ChronicDiseases, ref.Allergies,
		ref.KeyFindings, ref.TreatmentGiven, ref.ReferralReason, ref.Attachments,
		ref.DoctorName, ref.DoctorLicenseNo, ref.Status, ref.CreatedAt, ref.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*Referral, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), referral_number,
			COALESCE(patient_name,''), patient_age, COALESCE(patient_gender,''), COALESCE(patient_address,''), COALESCE(patient_phone,''), COALESCE(insurance_info,''),
			COALESCE(refer_to_hospital,''), COALESCE(chief_complaint,''), COALESCE(present_illness,''), COALESCE(chronic_diseases,''), COALESCE(allergies,''),
			COALESCE(key_findings,''), COALESCE(treatment_given,''), COALESCE(referral_reason,''), COALESCE(attachments,''),
			COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(status,'draft'), created_at, updated_at
		FROM referrals WHERE id = $1
	`
	ref := &Referral{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&ref.ID, &ref.TenantID, &ref.PatientID, &ref.DoctorID, &ref.VisitID, &ref.ReferralNumber,
		&ref.PatientName, &ref.PatientAge, &ref.PatientGender, &ref.PatientAddress, &ref.PatientPhone, &ref.InsuranceInfo,
		&ref.ReferToHospital, &ref.ChiefComplaint, &ref.PresentIllness, &ref.ChronicDiseases, &ref.Allergies,
		&ref.KeyFindings, &ref.TreatmentGiven, &ref.ReferralReason, &ref.Attachments,
		&ref.DoctorName, &ref.DoctorLicenseNo, &ref.Status, &ref.CreatedAt, &ref.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return ref, nil
}

func (r *Repository) List(tenantID string) ([]*Referral, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), referral_number,
			COALESCE(patient_name,''), patient_age, COALESCE(patient_gender,''), COALESCE(patient_address,''), COALESCE(patient_phone,''), COALESCE(insurance_info,''),
			COALESCE(refer_to_hospital,''), COALESCE(chief_complaint,''), COALESCE(present_illness,''), COALESCE(chronic_diseases,''), COALESCE(allergies,''),
			COALESCE(key_findings,''), COALESCE(treatment_given,''), COALESCE(referral_reason,''), COALESCE(attachments,''),
			COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(status,'draft'), created_at, updated_at
		FROM referrals WHERE tenant_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*Referral
	for rows.Next() {
		ref := &Referral{}
		if err := rows.Scan(
			&ref.ID, &ref.TenantID, &ref.PatientID, &ref.DoctorID, &ref.VisitID, &ref.ReferralNumber,
			&ref.PatientName, &ref.PatientAge, &ref.PatientGender, &ref.PatientAddress, &ref.PatientPhone, &ref.InsuranceInfo,
			&ref.ReferToHospital, &ref.ChiefComplaint, &ref.PresentIllness, &ref.ChronicDiseases, &ref.Allergies,
			&ref.KeyFindings, &ref.TreatmentGiven, &ref.ReferralReason, &ref.Attachments,
			&ref.DoctorName, &ref.DoctorLicenseNo, &ref.Status, &ref.CreatedAt, &ref.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, ref)
	}
	return results, nil
}

func (r *Repository) ListByPatient(tenantID, patientID string) ([]*Referral, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), referral_number,
			COALESCE(patient_name,''), patient_age, COALESCE(patient_gender,''), COALESCE(patient_address,''), COALESCE(patient_phone,''), COALESCE(insurance_info,''),
			COALESCE(refer_to_hospital,''), COALESCE(chief_complaint,''), COALESCE(present_illness,''), COALESCE(chronic_diseases,''), COALESCE(allergies,''),
			COALESCE(key_findings,''), COALESCE(treatment_given,''), COALESCE(referral_reason,''), COALESCE(attachments,''),
			COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(status,'draft'), created_at, updated_at
		FROM referrals WHERE tenant_id = $1 AND patient_id = $2 ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*Referral
	for rows.Next() {
		ref := &Referral{}
		if err := rows.Scan(
			&ref.ID, &ref.TenantID, &ref.PatientID, &ref.DoctorID, &ref.VisitID, &ref.ReferralNumber,
			&ref.PatientName, &ref.PatientAge, &ref.PatientGender, &ref.PatientAddress, &ref.PatientPhone, &ref.InsuranceInfo,
			&ref.ReferToHospital, &ref.ChiefComplaint, &ref.PresentIllness, &ref.ChronicDiseases, &ref.Allergies,
			&ref.KeyFindings, &ref.TreatmentGiven, &ref.ReferralReason, &ref.Attachments,
			&ref.DoctorName, &ref.DoctorLicenseNo, &ref.Status, &ref.CreatedAt, &ref.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, ref)
	}
	return results, nil
}

func (r *Repository) CountByDate(tenantID string, datePrefix string) (int, error) {
	var count int
	err := r.db.DB.QueryRow(`SELECT COUNT(*) FROM referrals WHERE tenant_id = $1 AND referral_number LIKE $2`, tenantID, datePrefix+"%").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Repository) Delete(id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM referrals WHERE id = $1`, id)
	return err
}

func (r *Repository) EnsureTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS referrals (
			id VARCHAR(36) PRIMARY KEY,
			tenant_id VARCHAR(36) NOT NULL,
			patient_id VARCHAR(36) NOT NULL,
			doctor_id VARCHAR(36) NOT NULL,
			visit_id VARCHAR(36) DEFAULT '',
			referral_number VARCHAR(50) NOT NULL,
			patient_name VARCHAR(255) DEFAULT '',
			patient_age INT DEFAULT 0,
			patient_gender VARCHAR(10) DEFAULT '',
			patient_address TEXT DEFAULT '',
			patient_phone VARCHAR(20) DEFAULT '',
			insurance_info TEXT DEFAULT '',
			refer_to_hospital VARCHAR(255) DEFAULT '',
			chief_complaint TEXT DEFAULT '',
			present_illness TEXT DEFAULT '',
			chronic_diseases TEXT DEFAULT '',
			allergies TEXT DEFAULT '',
			key_findings TEXT DEFAULT '',
			treatment_given TEXT DEFAULT '',
			referral_reason VARCHAR(50) DEFAULT '',
			attachments TEXT DEFAULT '',
			doctor_name VARCHAR(255) DEFAULT '',
			doctor_license_no VARCHAR(50) DEFAULT '',
			status VARCHAR(20) DEFAULT 'draft',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`
	_, err := r.db.DB.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create referrals table: %w", err)
	}
	return nil
}
