package doctor

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements DoctorRepository.
var _ DoctorRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(d *Doctor) error {
	d.ID = uuid.New().String()
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()

	query := `
		INSERT INTO doctors (id, tenant_id, name, license_number, specialty, phone, email, avatar_url, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.DB.Exec(query,
		d.ID, d.TenantID, d.Name, d.LicenseNumber, d.Specialty, d.Phone, d.Email, d.AvatarURL, d.IsActive,
		d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Doctor, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(license_number, ''), COALESCE(specialty, ''), COALESCE(phone, ''), COALESCE(email, ''), COALESCE(avatar_url, ''), is_active, created_at, updated_at
		FROM doctors
		WHERE id = $1 AND tenant_id = $2
	`

	d := &Doctor{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&d.ID, &d.TenantID, &d.Name, &d.LicenseNumber, &d.Specialty, &d.Phone, &d.Email, &d.AvatarURL, &d.IsActive,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (r *Repository) List(tenantID string) ([]*Doctor, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(license_number, ''), COALESCE(specialty, ''), COALESCE(phone, ''), COALESCE(email, ''), COALESCE(avatar_url, ''), is_active, created_at, updated_at
		FROM doctors
		WHERE tenant_id = $1
		ORDER BY name ASC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var doctors []*Doctor
	for rows.Next() {
		d := &Doctor{}
		if err := rows.Scan(
			&d.ID, &d.TenantID, &d.Name, &d.LicenseNumber, &d.Specialty, &d.Phone, &d.Email, &d.AvatarURL, &d.IsActive,
			&d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		doctors = append(doctors, d)
	}
	return doctors, nil
}

func (r *Repository) Update(d *Doctor) error {
	d.UpdatedAt = time.Now()

	query := `
		UPDATE doctors
		SET name = $1, license_number = $2, specialty = $3, phone = $4, email = $5, avatar_url = $6, is_active = $7, updated_at = $8
		WHERE id = $9 AND tenant_id = $10
	`

	_, err := r.db.DB.Exec(query,
		d.Name, d.LicenseNumber, d.Specialty, d.Phone, d.Email, d.AvatarURL, d.IsActive,
		d.UpdatedAt, d.ID, d.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM doctors WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}
