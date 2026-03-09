package clinic

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements ClinicRepository.
var _ ClinicRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(c *Clinic) error {
	c.ID = uuid.New().String()
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()

	query := `
		INSERT INTO clinics (id, tenant_id, name, address, phone, logo_url, is_active, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query,
		c.ID, c.TenantID, c.Name, c.Address, c.Phone, c.LogoURL, c.IsActive,
		c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Clinic, error) {
	query := `
		SELECT id::text, tenant_id::text, name, COALESCE(address, ''), COALESCE(phone, ''), COALESCE(logo_url, ''), is_active, created_at, updated_at
		FROM clinics
		WHERE id = $1::uuid AND tenant_id = $2::uuid
	`
	c := &Clinic{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&c.ID, &c.TenantID, &c.Name, &c.Address, &c.Phone, &c.LogoURL, &c.IsActive,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) List(tenantID string) ([]*Clinic, error) {
	query := `
		SELECT id::text, tenant_id::text, name, COALESCE(address, ''), COALESCE(phone, ''), COALESCE(logo_url, ''), is_active, created_at, updated_at
		FROM clinics
		WHERE tenant_id = $1::uuid
		ORDER BY name ASC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clinics []*Clinic
	for rows.Next() {
		c := &Clinic{}
		if err := rows.Scan(
			&c.ID, &c.TenantID, &c.Name, &c.Address, &c.Phone, &c.LogoURL, &c.IsActive,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		clinics = append(clinics, c)
	}
	return clinics, nil
}

func (r *Repository) Update(c *Clinic) error {
	c.UpdatedAt = time.Now()

	query := `
		UPDATE clinics
		SET name = $1, address = $2, phone = $3, logo_url = $4, is_active = $5, updated_at = $6
		WHERE id = $7::uuid AND tenant_id = $8::uuid
	`
	_, err := r.db.DB.Exec(query,
		c.Name, c.Address, c.Phone, c.LogoURL, c.IsActive,
		c.UpdatedAt, c.ID, c.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM clinics WHERE id = $1::uuid AND tenant_id = $2::uuid`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

// --- Doctor junction ---

func (r *Repository) AddDoctor(clinicID, doctorID string) error {
	query := `INSERT INTO clinic_doctors (clinic_id, doctor_id) VALUES ($1::uuid, $2::uuid) ON CONFLICT DO NOTHING`
	_, err := r.db.DB.Exec(query, clinicID, doctorID)
	return err
}

func (r *Repository) RemoveDoctor(clinicID, doctorID string) error {
	query := `DELETE FROM clinic_doctors WHERE clinic_id = $1::uuid AND doctor_id = $2::uuid`
	_, err := r.db.DB.Exec(query, clinicID, doctorID)
	return err
}

func (r *Repository) ListDoctorIDs(clinicID string) ([]string, error) {
	query := `SELECT doctor_id::text FROM clinic_doctors WHERE clinic_id = $1::uuid`
	rows, err := r.db.DB.Query(query, clinicID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// --- Patient junction ---

func (r *Repository) AddPatient(clinicID, patientID string) error {
	query := `INSERT INTO clinic_patients (clinic_id, patient_id) VALUES ($1::uuid, $2::uuid) ON CONFLICT DO NOTHING`
	_, err := r.db.DB.Exec(query, clinicID, patientID)
	return err
}

func (r *Repository) RemovePatient(clinicID, patientID string) error {
	query := `DELETE FROM clinic_patients WHERE clinic_id = $1::uuid AND patient_id = $2::uuid`
	_, err := r.db.DB.Exec(query, clinicID, patientID)
	return err
}

func (r *Repository) ListPatientIDs(clinicID string) ([]string, error) {
	query := `SELECT patient_id::text FROM clinic_patients WHERE clinic_id = $1::uuid`
	rows, err := r.db.DB.Query(query, clinicID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}
