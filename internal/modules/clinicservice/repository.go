package clinicservice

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

func (r *Repository) Create(s *ClinicService) error {
	s.ID = uuid.New().String()
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()

	if s.DoctorFeeType == "" {
		s.DoctorFeeType = "fixed"
	}
	query := `
		INSERT INTO clinic_services (id, tenant_id, name, description, category, price, doctor_fee, doctor_fee_type, duration_minutes, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, err := r.db.DB.Exec(query,
		s.ID, s.TenantID, s.Name, s.Description, s.Category, s.Price, s.DoctorFee, s.DoctorFeeType, s.DurationMinutes, s.IsActive,
		s.CreatedAt, s.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*ClinicService, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(description, ''), COALESCE(category, ''), price, doctor_fee, COALESCE(doctor_fee_type,'fixed'), duration_minutes, is_active, created_at, updated_at
		FROM clinic_services
		WHERE id = $1 AND tenant_id = $2
	`

	s := &ClinicService{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&s.ID, &s.TenantID, &s.Name, &s.Description, &s.Category, &s.Price, &s.DoctorFee, &s.DoctorFeeType, &s.DurationMinutes, &s.IsActive,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *Repository) List(tenantID string) ([]*ClinicService, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(description, ''), COALESCE(category, ''), price, doctor_fee, COALESCE(doctor_fee_type,'fixed'), duration_minutes, is_active, created_at, updated_at
		FROM clinic_services
		WHERE tenant_id = $1
		ORDER BY category ASC, name ASC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []*ClinicService
	for rows.Next() {
		s := &ClinicService{}
		if err := rows.Scan(
			&s.ID, &s.TenantID, &s.Name, &s.Description, &s.Category, &s.Price, &s.DoctorFee, &s.DoctorFeeType, &s.DurationMinutes, &s.IsActive,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, nil
}

func (r *Repository) Update(s *ClinicService) error {
	s.UpdatedAt = time.Now()

	query := `
		UPDATE clinic_services
		SET name = $1, description = $2, category = $3, price = $4, doctor_fee = $5, doctor_fee_type = $6, duration_minutes = $7, is_active = $8, updated_at = $9
		WHERE id = $10 AND tenant_id = $11
	`

	_, err := r.db.DB.Exec(query,
		s.Name, s.Description, s.Category, s.Price, s.DoctorFee, s.DoctorFeeType, s.DurationMinutes, s.IsActive,
		s.UpdatedAt, s.ID, s.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM clinic_services WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}
