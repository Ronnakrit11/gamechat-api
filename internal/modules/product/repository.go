package product

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements ProductRepository.
var _ ProductRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(p *Product) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	query := `
		INSERT INTO products (id, tenant_id, name, description, price, unit, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.db.DB.Exec(query,
		p.ID, p.TenantID, p.Name, p.Description, p.Price, p.Unit, p.IsActive,
		p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*Product, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(description, ''), price, COALESCE(unit, ''), is_active, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	p := &Product{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Price, &p.Unit, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) List(tenantID string) ([]*Product, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(description, ''), price, COALESCE(unit, ''), is_active, created_at, updated_at
		FROM products
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*Product
	for rows.Next() {
		p := &Product{}
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Price, &p.Unit, &p.IsActive,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *Repository) Update(p *Product) error {
	p.UpdatedAt = time.Now()

	query := `
		UPDATE products
		SET name = $1, description = $2, price = $3, unit = $4, is_active = $5, updated_at = $6
		WHERE id = $7
	`

	_, err := r.db.DB.Exec(query,
		p.Name, p.Description, p.Price, p.Unit, p.IsActive,
		p.UpdatedAt, p.ID,
	)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM products WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}
