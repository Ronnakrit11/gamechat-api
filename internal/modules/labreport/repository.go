package labreport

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

func (r *Repository) Create(l *LabResult) error {
	l.ID = uuid.New().String()
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	if l.TestedAt.IsZero() {
		l.TestedAt = time.Now()
	}

	query := `
		INSERT INTO opd_lab_results (id, tenant_id, visit_id, patient_id, test_name, test_category,
			result, normal_range, unit, is_abnormal, image_url, notes, tested_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`
	_, err := r.db.DB.Exec(query,
		l.ID, l.TenantID, l.VisitID, l.PatientID, l.TestName, l.TestCategory,
		l.Result, l.NormalRange, l.Unit, l.IsAbnormal, l.ImageURL, l.Notes, l.TestedAt, l.CreatedAt, l.UpdatedAt,
	)
	return err
}

func (r *Repository) ListByVisit(visitID string) ([]*LabResult, error) {
	query := `
		SELECT id, tenant_id, visit_id, patient_id, test_name, COALESCE(test_category, 'lab'),
			COALESCE(result, ''), COALESCE(normal_range, ''), COALESCE(unit, ''), is_abnormal,
			COALESCE(image_url, ''), COALESCE(notes, ''), tested_at, created_at, updated_at
		FROM opd_lab_results
		WHERE visit_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.DB.Query(query, visitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*LabResult
	for rows.Next() {
		l := &LabResult{}
		if err := rows.Scan(
			&l.ID, &l.TenantID, &l.VisitID, &l.PatientID, &l.TestName, &l.TestCategory,
			&l.Result, &l.NormalRange, &l.Unit, &l.IsAbnormal,
			&l.ImageURL, &l.Notes, &l.TestedAt, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, l)
	}
	return results, nil
}

func (r *Repository) ListByPatient(tenantID, patientID string) ([]*LabResult, error) {
	query := `
		SELECT id, tenant_id, visit_id, patient_id, test_name, COALESCE(test_category, 'lab'),
			COALESCE(result, ''), COALESCE(normal_range, ''), COALESCE(unit, ''), is_abnormal,
			COALESCE(image_url, ''), COALESCE(notes, ''), tested_at, created_at, updated_at
		FROM opd_lab_results
		WHERE tenant_id = $1 AND patient_id = $2
		ORDER BY tested_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*LabResult
	for rows.Next() {
		l := &LabResult{}
		if err := rows.Scan(
			&l.ID, &l.TenantID, &l.VisitID, &l.PatientID, &l.TestName, &l.TestCategory,
			&l.Result, &l.NormalRange, &l.Unit, &l.IsAbnormal,
			&l.ImageURL, &l.Notes, &l.TestedAt, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, l)
	}
	return results, nil
}

func (r *Repository) Update(l *LabResult) error {
	l.UpdatedAt = time.Now()
	query := `
		UPDATE opd_lab_results
		SET test_name = $1, test_category = $2, result = $3, normal_range = $4, unit = $5,
			is_abnormal = $6, image_url = $7, notes = $8, tested_at = $9, updated_at = $10
		WHERE id = $11 AND tenant_id = $12
	`
	_, err := r.db.DB.Exec(query,
		l.TestName, l.TestCategory, l.Result, l.NormalRange, l.Unit,
		l.IsAbnormal, l.ImageURL, l.Notes, l.TestedAt, l.UpdatedAt, l.ID, l.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM opd_lab_results WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}
