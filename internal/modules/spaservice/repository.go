package spaservice

import (
	"database/sql"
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

func (r *Repository) Create(s *SpaService) error {
	s.ID = uuid.New().String()
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()

	query := `
		INSERT INTO spa_services (id, tenant_id, branch_id, name, description, category, price, duration_minutes, image_url, is_active, created_at, updated_at)
		VALUES ($1, $2, CASE WHEN $3='' THEN NULL ELSE $3::uuid END, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.DB.Exec(query,
		s.ID, s.TenantID, s.BranchID, s.Name, s.Description, s.Category, s.Price, s.DurationMinutes, s.ImageURL, s.IsActive, s.CreatedAt, s.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*SpaService, error) {
	query := `
		SELECT id, tenant_id, COALESCE(branch_id::text,''), name, COALESCE(description,''), COALESCE(category,''), price, duration_minutes, COALESCE(image_url,''), is_active, created_at, updated_at
		FROM spa_services WHERE id = $1 AND tenant_id = $2
	`
	s := &SpaService{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&s.ID, &s.TenantID, &s.BranchID, &s.Name, &s.Description, &s.Category, &s.Price, &s.DurationMinutes, &s.ImageURL, &s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *Repository) List(tenantID string) ([]*SpaService, error) {
	return r.ListByBranch(tenantID, "")
}

func (r *Repository) ListByBranch(tenantID, branchID string) ([]*SpaService, error) {
	var rows *sql.Rows
	var err error
	if branchID != "" {
		query := `
			SELECT id, tenant_id, COALESCE(branch_id::text,''), name, COALESCE(description,''), COALESCE(category,''), price, duration_minutes, COALESCE(image_url,''), is_active, created_at, updated_at
			FROM spa_services WHERE tenant_id = $1 AND branch_id = $2::uuid ORDER BY name ASC
		`
		rows, err = r.db.DB.Query(query, tenantID, branchID)
	} else {
		query := `
			SELECT id, tenant_id, COALESCE(branch_id::text,''), name, COALESCE(description,''), COALESCE(category,''), price, duration_minutes, COALESCE(image_url,''), is_active, created_at, updated_at
			FROM spa_services WHERE tenant_id = $1 ORDER BY name ASC
		`
		rows, err = r.db.DB.Query(query, tenantID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []*SpaService
	for rows.Next() {
		s := &SpaService{}
		if err := rows.Scan(
			&s.ID, &s.TenantID, &s.BranchID, &s.Name, &s.Description, &s.Category, &s.Price, &s.DurationMinutes, &s.ImageURL, &s.IsActive, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, nil
}

func (r *Repository) Update(s *SpaService) error {
	s.UpdatedAt = time.Now()
	query := `
		UPDATE spa_services SET name=$1, description=$2, category=$3, price=$4, duration_minutes=$5, image_url=$6, is_active=$7, branch_id=CASE WHEN $8='' THEN NULL ELSE $8::uuid END, updated_at=$9
		WHERE id=$10 AND tenant_id=$11
	`
	_, err := r.db.DB.Exec(query,
		s.Name, s.Description, s.Category, s.Price, s.DurationMinutes, s.ImageURL, s.IsActive, s.BranchID, s.UpdatedAt, s.ID, s.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM spa_services WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}
