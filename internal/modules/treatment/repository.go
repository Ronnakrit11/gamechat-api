package treatment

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

func (r *Repository) Create(t *TreatmentRecord) error {
	t.ID = uuid.New().String()
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()

	query := `
		INSERT INTO treatment_records (id, tenant_id, patient_id, doctor_id, appointment_id, chief_complaint, present_illness,
			vital_bp, vital_hr, vital_temp, vital_rr, vital_weight, vital_height,
			diagnosis, icd10_code, treatment_plan, procedures_done, notes, created_at, updated_at)
		VALUES ($1, $2, $3, NULLIF($4,'')::uuid, NULLIF($5,'')::uuid, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
	`

	_, err := r.db.DB.Exec(query,
		t.ID, t.TenantID, t.PatientID, t.DoctorID, t.AppointmentID,
		t.ChiefComplaint, t.PresentIllness,
		t.VitalBP, t.VitalHR, t.VitalTemp, t.VitalRR, t.VitalWeight, t.VitalHeight,
		t.Diagnosis, t.ICD10Code, t.TreatmentPlan, t.ProceduresDone, t.Notes,
		t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*TreatmentRecord, error) {
	query := `
		SELECT t.id, t.tenant_id, t.patient_id, COALESCE(t.doctor_id::text, ''), COALESCE(t.appointment_id::text, ''),
			COALESCE(t.chief_complaint, ''), COALESCE(t.present_illness, ''),
			COALESCE(t.vital_bp, ''), t.vital_hr, t.vital_temp, t.vital_rr, t.vital_weight, t.vital_height,
			COALESCE(t.diagnosis, ''), COALESCE(t.icd10_code, ''), COALESCE(t.treatment_plan, ''), COALESCE(t.procedures_done, ''), COALESCE(t.notes, ''),
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''),
			t.created_at, t.updated_at
		FROM treatment_records t
		LEFT JOIN patients p ON t.patient_id = p.id
		LEFT JOIN doctors d ON t.doctor_id = d.id
		WHERE t.id = $1 AND t.tenant_id = $2
	`

	tr := &TreatmentRecord{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&tr.ID, &tr.TenantID, &tr.PatientID, &tr.DoctorID, &tr.AppointmentID,
		&tr.ChiefComplaint, &tr.PresentIllness,
		&tr.VitalBP, &tr.VitalHR, &tr.VitalTemp, &tr.VitalRR, &tr.VitalWeight, &tr.VitalHeight,
		&tr.Diagnosis, &tr.ICD10Code, &tr.TreatmentPlan, &tr.ProceduresDone, &tr.Notes,
		&tr.PatientName, &tr.DoctorName,
		&tr.CreatedAt, &tr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return tr, nil
}

func (r *Repository) ListByPatient(tenantID, patientID string) ([]*TreatmentRecord, error) {
	query := `
		SELECT t.id, t.tenant_id, t.patient_id, COALESCE(t.doctor_id::text, ''), COALESCE(t.appointment_id::text, ''),
			COALESCE(t.chief_complaint, ''), COALESCE(t.present_illness, ''),
			COALESCE(t.vital_bp, ''), t.vital_hr, t.vital_temp, t.vital_rr, t.vital_weight, t.vital_height,
			COALESCE(t.diagnosis, ''), COALESCE(t.icd10_code, ''), COALESCE(t.treatment_plan, ''), COALESCE(t.procedures_done, ''), COALESCE(t.notes, ''),
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''),
			t.created_at, t.updated_at
		FROM treatment_records t
		LEFT JOIN patients p ON t.patient_id = p.id
		LEFT JOIN doctors d ON t.doctor_id = d.id
		WHERE t.tenant_id = $1 AND t.patient_id = $2
		ORDER BY t.created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*TreatmentRecord
	for rows.Next() {
		tr := &TreatmentRecord{}
		if err := rows.Scan(
			&tr.ID, &tr.TenantID, &tr.PatientID, &tr.DoctorID, &tr.AppointmentID,
			&tr.ChiefComplaint, &tr.PresentIllness,
			&tr.VitalBP, &tr.VitalHR, &tr.VitalTemp, &tr.VitalRR, &tr.VitalWeight, &tr.VitalHeight,
			&tr.Diagnosis, &tr.ICD10Code, &tr.TreatmentPlan, &tr.ProceduresDone, &tr.Notes,
			&tr.PatientName, &tr.DoctorName,
			&tr.CreatedAt, &tr.UpdatedAt,
		); err != nil {
			return nil, err
		}
		records = append(records, tr)
	}
	return records, nil
}

func (r *Repository) Update(t *TreatmentRecord) error {
	t.UpdatedAt = time.Now()

	query := `
		UPDATE treatment_records
		SET doctor_id = NULLIF($1,'')::uuid, chief_complaint = $2, present_illness = $3,
			vital_bp = $4, vital_hr = $5, vital_temp = $6, vital_rr = $7, vital_weight = $8, vital_height = $9,
			diagnosis = $10, icd10_code = $11, treatment_plan = $12, procedures_done = $13, notes = $14, updated_at = $15
		WHERE id = $16 AND tenant_id = $17
	`

	_, err := r.db.DB.Exec(query,
		t.DoctorID, t.ChiefComplaint, t.PresentIllness,
		t.VitalBP, t.VitalHR, t.VitalTemp, t.VitalRR, t.VitalWeight, t.VitalHeight,
		t.Diagnosis, t.ICD10Code, t.TreatmentPlan, t.ProceduresDone, t.Notes,
		t.UpdatedAt, t.ID, t.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM treatment_records WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) AddImage(img *TreatmentImage) error {
	img.ID = uuid.New().String()
	img.CreatedAt = time.Now()

	query := `
		INSERT INTO treatment_images (id, treatment_record_id, image_url, image_type, caption, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.DB.Exec(query, img.ID, img.TreatmentRecordID, img.ImageURL, img.ImageType, img.Caption, img.CreatedAt)
	return err
}

func (r *Repository) ListImages(treatmentRecordID string) ([]*TreatmentImage, error) {
	query := `
		SELECT id, treatment_record_id, image_url, COALESCE(image_type, 'other'), COALESCE(caption, ''), created_at
		FROM treatment_images
		WHERE treatment_record_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.DB.Query(query, treatmentRecordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []*TreatmentImage
	for rows.Next() {
		img := &TreatmentImage{}
		if err := rows.Scan(&img.ID, &img.TreatmentRecordID, &img.ImageURL, &img.ImageType, &img.Caption, &img.CreatedAt); err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, nil
}

func (r *Repository) DeleteImage(id string) error {
	query := `DELETE FROM treatment_images WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}
