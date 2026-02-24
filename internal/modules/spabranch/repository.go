package spabranch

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

func (r *Repository) Create(b *SpaBranch) error {
	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()

	query := `
		INSERT INTO spa_branches (id, tenant_id, name, address, phone, logo_url, is_active, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query,
		b.ID, b.TenantID, b.Name, b.Address, b.Phone, b.LogoURL, b.IsActive,
		b.CreatedAt, b.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*SpaBranch, error) {
	query := `
		SELECT id::text, tenant_id::text, name, COALESCE(address, ''), COALESCE(phone, ''), COALESCE(logo_url, ''), is_active, created_at, updated_at
		FROM spa_branches
		WHERE id = $1::uuid AND tenant_id = $2::uuid
	`
	b := &SpaBranch{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&b.ID, &b.TenantID, &b.Name, &b.Address, &b.Phone, &b.LogoURL, &b.IsActive,
		&b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (r *Repository) List(tenantID string) ([]*SpaBranch, error) {
	query := `
		SELECT id::text, tenant_id::text, name, COALESCE(address, ''), COALESCE(phone, ''), COALESCE(logo_url, ''), is_active, created_at, updated_at
		FROM spa_branches
		WHERE tenant_id = $1::uuid
		ORDER BY name ASC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var branches []*SpaBranch
	for rows.Next() {
		b := &SpaBranch{}
		if err := rows.Scan(
			&b.ID, &b.TenantID, &b.Name, &b.Address, &b.Phone, &b.LogoURL, &b.IsActive,
			&b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		branches = append(branches, b)
	}
	return branches, nil
}

func (r *Repository) Update(b *SpaBranch) error {
	b.UpdatedAt = time.Now()

	query := `
		UPDATE spa_branches
		SET name = $1, address = $2, phone = $3, logo_url = $4, is_active = $5, updated_at = $6
		WHERE id = $7::uuid AND tenant_id = $8::uuid
	`
	_, err := r.db.DB.Exec(query,
		b.Name, b.Address, b.Phone, b.LogoURL, b.IsActive,
		b.UpdatedAt, b.ID, b.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM spa_branches WHERE id = $1::uuid AND tenant_id = $2::uuid`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}
