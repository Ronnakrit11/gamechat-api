package facechart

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

func (r *Repository) Create(fc *FaceChart) error {
	fc.ID = uuid.New().String()
	fc.CreatedAt = time.Now()
	fc.UpdatedAt = time.Now()

	query := `
		INSERT INTO opd_face_charts (id, tenant_id, visit_id, patient_id, template_type, annotations_json, image_url, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.DB.Exec(query,
		fc.ID, fc.TenantID, fc.VisitID, fc.PatientID, fc.TemplateType, fc.AnnotationsJSON, fc.ImageURL, fc.Notes, fc.CreatedAt, fc.UpdatedAt,
	)
	return err
}

func (r *Repository) ListByVisit(visitID string) ([]*FaceChart, error) {
	query := `
		SELECT id, tenant_id, visit_id, patient_id, COALESCE(template_type, 'face_front'),
			COALESCE(annotations_json, '[]'), COALESCE(image_url, ''), COALESCE(notes, ''), created_at, updated_at
		FROM opd_face_charts
		WHERE visit_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.DB.Query(query, visitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var charts []*FaceChart
	for rows.Next() {
		fc := &FaceChart{}
		if err := rows.Scan(
			&fc.ID, &fc.TenantID, &fc.VisitID, &fc.PatientID, &fc.TemplateType,
			&fc.AnnotationsJSON, &fc.ImageURL, &fc.Notes, &fc.CreatedAt, &fc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		charts = append(charts, fc)
	}
	return charts, nil
}

func (r *Repository) Update(fc *FaceChart) error {
	fc.UpdatedAt = time.Now()
	query := `
		UPDATE opd_face_charts
		SET template_type = $1, annotations_json = $2, image_url = $3, notes = $4, updated_at = $5
		WHERE id = $6 AND tenant_id = $7
	`
	_, err := r.db.DB.Exec(query,
		fc.TemplateType, fc.AnnotationsJSON, fc.ImageURL, fc.Notes, fc.UpdatedAt, fc.ID, fc.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM opd_face_charts WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}
