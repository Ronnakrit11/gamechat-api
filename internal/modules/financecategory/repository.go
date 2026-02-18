package financecategory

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

func (r *Repository) Create(cat *FinanceCategory) error {
	cat.ID = uuid.New().String()
	cat.CreatedAt = time.Now()
	cat.UpdatedAt = time.Now()
	if cat.Color == "" {
		cat.Color = "#6366f1"
	}

	query := `
		INSERT INTO finance_categories (id, tenant_id, name, type, color, icon, is_active, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query, cat.ID, cat.TenantID, cat.Name, cat.Type, cat.Color, cat.Icon, cat.IsActive, cat.CreatedAt, cat.UpdatedAt)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*FinanceCategory, error) {
	query := `
		SELECT id, tenant_id, name, type, COALESCE(color,'#6366f1'), COALESCE(icon,''), is_active, created_at, updated_at
		FROM finance_categories WHERE id=$1 AND tenant_id=$2
	`
	cat := &FinanceCategory{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&cat.ID, &cat.TenantID, &cat.Name, &cat.Type, &cat.Color, &cat.Icon, &cat.IsActive, &cat.CreatedAt, &cat.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return cat, nil
}

func (r *Repository) List(tenantID, catType string) ([]*FinanceCategory, error) {
	query := `
		SELECT id, tenant_id, name, type, COALESCE(color,'#6366f1'), COALESCE(icon,''), is_active, created_at, updated_at
		FROM finance_categories WHERE tenant_id=$1
	`
	args := []interface{}{tenantID}
	if catType != "" {
		query += ` AND type=$2`
		args = append(args, catType)
	}
	query += ` ORDER BY name ASC`

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []*FinanceCategory
	for rows.Next() {
		cat := &FinanceCategory{}
		if err := rows.Scan(&cat.ID, &cat.TenantID, &cat.Name, &cat.Type, &cat.Color, &cat.Icon, &cat.IsActive, &cat.CreatedAt, &cat.UpdatedAt); err != nil {
			return nil, err
		}
		cats = append(cats, cat)
	}
	return cats, nil
}

func (r *Repository) Update(cat *FinanceCategory) error {
	cat.UpdatedAt = time.Now()
	query := `
		UPDATE finance_categories SET name=$1, type=$2, color=$3, icon=$4, is_active=$5, updated_at=$6
		WHERE id=$7 AND tenant_id=$8
	`
	_, err := r.db.DB.Exec(query, cat.Name, cat.Type, cat.Color, cat.Icon, cat.IsActive, cat.UpdatedAt, cat.ID, cat.TenantID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM finance_categories WHERE id=$1 AND tenant_id=$2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}
