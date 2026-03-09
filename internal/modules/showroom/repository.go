package showroom

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements ShowroomRepository.
var _ ShowroomRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(s *Showroom) error {
	s.ID = uuid.New().String()
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()
	s.IsActive = true
	_, err := r.db.DB.Exec(`INSERT INTO showrooms (id,tenant_id,name,address,phone,logo_url,is_active,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		s.ID, s.TenantID, s.Name, s.Address, s.Phone, s.LogoURL, s.IsActive, s.CreatedAt, s.UpdatedAt)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Showroom, error) {
	s := &Showroom{}
	err := r.db.DB.QueryRow(`SELECT id,tenant_id,name,COALESCE(address,''),COALESCE(phone,''),COALESCE(logo_url,''),is_active,created_at,updated_at FROM showrooms WHERE tenant_id=$1 AND id=$2`, tenantID, id).
		Scan(&s.ID, &s.TenantID, &s.Name, &s.Address, &s.Phone, &s.LogoURL, &s.IsActive, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *Repository) List(tenantID string) ([]*Showroom, error) {
	rows, err := r.db.DB.Query(`SELECT id,tenant_id,name,COALESCE(address,''),COALESCE(phone,''),COALESCE(logo_url,''),is_active,created_at,updated_at FROM showrooms WHERE tenant_id=$1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*Showroom
	for rows.Next() {
		s := &Showroom{}
		if err := rows.Scan(&s.ID, &s.TenantID, &s.Name, &s.Address, &s.Phone, &s.LogoURL, &s.IsActive, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func (r *Repository) Update(s *Showroom) error {
	s.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE showrooms SET name=$1,address=$2,phone=$3,logo_url=$4,is_active=$5,updated_at=$6 WHERE tenant_id=$7 AND id=$8`,
		s.Name, s.Address, s.Phone, s.LogoURL, s.IsActive, s.UpdatedAt, s.TenantID, s.ID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM showrooms WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}
