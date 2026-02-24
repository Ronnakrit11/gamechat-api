package allergyalert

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

func (r *Repository) Create(a *AllergyAlert) error {
	a.ID = uuid.New().String()
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()

	query := `
		INSERT INTO patient_allergy_alerts (id, tenant_id, patient_id, alert_type, name, severity, reaction, notes, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.DB.Exec(query,
		a.ID, a.TenantID, a.PatientID, a.AlertType, a.Name, a.Severity, a.Reaction, a.Notes, a.IsActive,
		a.CreatedAt, a.UpdatedAt,
	)
	return err
}

func (r *Repository) ListByPatient(tenantID, patientID string) ([]*AllergyAlert, error) {
	query := `
		SELECT id, tenant_id, patient_id, COALESCE(alert_type, 'drug_allergy'), name, COALESCE(severity, 'moderate'),
			COALESCE(reaction, ''), COALESCE(notes, ''), is_active, created_at, updated_at
		FROM patient_allergy_alerts
		WHERE tenant_id = $1 AND patient_id = $2
		ORDER BY is_active DESC, severity DESC, created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*AllergyAlert
	for rows.Next() {
		a := &AllergyAlert{}
		if err := rows.Scan(
			&a.ID, &a.TenantID, &a.PatientID, &a.AlertType, &a.Name, &a.Severity,
			&a.Reaction, &a.Notes, &a.IsActive, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

func (r *Repository) Update(a *AllergyAlert) error {
	a.UpdatedAt = time.Now()
	query := `
		UPDATE patient_allergy_alerts
		SET alert_type = $1, name = $2, severity = $3, reaction = $4, notes = $5, is_active = $6, updated_at = $7
		WHERE id = $8 AND tenant_id = $9
	`
	_, err := r.db.DB.Exec(query,
		a.AlertType, a.Name, a.Severity, a.Reaction, a.Notes, a.IsActive, a.UpdatedAt, a.ID, a.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM patient_allergy_alerts WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}
