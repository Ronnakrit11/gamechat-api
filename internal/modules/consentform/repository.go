package consentform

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

func (r *Repository) Create(cf *ConsentForm) error {
	cf.ID = uuid.New().String()
	cf.CreatedAt = time.Now()
	cf.UpdatedAt = time.Now()

	query := `
		INSERT INTO consent_forms (id, tenant_id, patient_id, doctor_id, visit_id, patient_name, consent_date,
			procedure_name, procedure_objective, risks, alternatives, after_care,
			is_consented, decline_reason, doctor_name, doctor_license_no, witness_name, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)
	`

	_, err := r.db.DB.Exec(query,
		cf.ID, cf.TenantID, cf.PatientID, cf.DoctorID, cf.VisitID, cf.PatientName, cf.ConsentDate,
		cf.ProcedureName, cf.ProcedureObjective, cf.Risks, cf.Alternatives, cf.AfterCare,
		cf.IsConsented, cf.DeclineReason, cf.DoctorName, cf.DoctorLicenseNo, cf.WitnessName, cf.Status, cf.CreatedAt, cf.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*ConsentForm, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), COALESCE(patient_name,''), COALESCE(consent_date,''),
			COALESCE(procedure_name,''), COALESCE(procedure_objective,''), COALESCE(risks,''), COALESCE(alternatives,''), COALESCE(after_care,''),
			is_consented, COALESCE(decline_reason,''), COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(witness_name,''), COALESCE(status,'draft'), created_at, updated_at
		FROM consent_forms WHERE id = $1
	`
	cf := &ConsentForm{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&cf.ID, &cf.TenantID, &cf.PatientID, &cf.DoctorID, &cf.VisitID, &cf.PatientName, &cf.ConsentDate,
		&cf.ProcedureName, &cf.ProcedureObjective, &cf.Risks, &cf.Alternatives, &cf.AfterCare,
		&cf.IsConsented, &cf.DeclineReason, &cf.DoctorName, &cf.DoctorLicenseNo, &cf.WitnessName, &cf.Status, &cf.CreatedAt, &cf.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return cf, nil
}

func (r *Repository) List(tenantID string) ([]*ConsentForm, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), COALESCE(patient_name,''), COALESCE(consent_date,''),
			COALESCE(procedure_name,''), COALESCE(procedure_objective,''), COALESCE(risks,''), COALESCE(alternatives,''), COALESCE(after_care,''),
			is_consented, COALESCE(decline_reason,''), COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(witness_name,''), COALESCE(status,'draft'), created_at, updated_at
		FROM consent_forms WHERE tenant_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*ConsentForm
	for rows.Next() {
		cf := &ConsentForm{}
		if err := rows.Scan(
			&cf.ID, &cf.TenantID, &cf.PatientID, &cf.DoctorID, &cf.VisitID, &cf.PatientName, &cf.ConsentDate,
			&cf.ProcedureName, &cf.ProcedureObjective, &cf.Risks, &cf.Alternatives, &cf.AfterCare,
			&cf.IsConsented, &cf.DeclineReason, &cf.DoctorName, &cf.DoctorLicenseNo, &cf.WitnessName, &cf.Status, &cf.CreatedAt, &cf.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, cf)
	}
	return results, nil
}

func (r *Repository) ListByPatient(tenantID, patientID string) ([]*ConsentForm, error) {
	query := `
		SELECT id, tenant_id, patient_id, doctor_id, COALESCE(visit_id,''), COALESCE(patient_name,''), COALESCE(consent_date,''),
			COALESCE(procedure_name,''), COALESCE(procedure_objective,''), COALESCE(risks,''), COALESCE(alternatives,''), COALESCE(after_care,''),
			is_consented, COALESCE(decline_reason,''), COALESCE(doctor_name,''), COALESCE(doctor_license_no,''), COALESCE(witness_name,''), COALESCE(status,'draft'), created_at, updated_at
		FROM consent_forms WHERE tenant_id = $1 AND patient_id = $2 ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*ConsentForm
	for rows.Next() {
		cf := &ConsentForm{}
		if err := rows.Scan(
			&cf.ID, &cf.TenantID, &cf.PatientID, &cf.DoctorID, &cf.VisitID, &cf.PatientName, &cf.ConsentDate,
			&cf.ProcedureName, &cf.ProcedureObjective, &cf.Risks, &cf.Alternatives, &cf.AfterCare,
			&cf.IsConsented, &cf.DeclineReason, &cf.DoctorName, &cf.DoctorLicenseNo, &cf.WitnessName, &cf.Status, &cf.CreatedAt, &cf.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, cf)
	}
	return results, nil
}

func (r *Repository) Delete(id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM consent_forms WHERE id = $1`, id)
	return err
}

func (r *Repository) EnsureTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS consent_forms (
			id VARCHAR(36) PRIMARY KEY,
			tenant_id VARCHAR(36) NOT NULL,
			patient_id VARCHAR(36) NOT NULL,
			doctor_id VARCHAR(36) NOT NULL,
			visit_id VARCHAR(36) DEFAULT '',
			patient_name VARCHAR(255) DEFAULT '',
			consent_date VARCHAR(20) DEFAULT '',
			procedure_name VARCHAR(255) DEFAULT '',
			procedure_objective TEXT DEFAULT '',
			risks TEXT DEFAULT '',
			alternatives TEXT DEFAULT '',
			after_care TEXT DEFAULT '',
			is_consented BOOLEAN DEFAULT false,
			decline_reason TEXT DEFAULT '',
			doctor_name VARCHAR(255) DEFAULT '',
			doctor_license_no VARCHAR(50) DEFAULT '',
			witness_name VARCHAR(255) DEFAULT '',
			status VARCHAR(20) DEFAULT 'draft',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`
	_, err := r.db.DB.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create consent_forms table: %w", err)
	}
	return nil
}
