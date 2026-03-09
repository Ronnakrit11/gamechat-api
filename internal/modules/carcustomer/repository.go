package carcustomer

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements CarCustomerRepository.
var _ CarCustomerRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(c *CarCustomer) error {
	c.ID = uuid.New().String()
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`INSERT INTO car_customers (id,tenant_id,first_name,last_name,phone,email,line_id,address,notes,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		c.ID, c.TenantID, c.FirstName, c.LastName, c.Phone, c.Email, c.LineID, c.Address, c.Notes, c.CreatedAt, c.UpdatedAt)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*CarCustomer, error) {
	c := &CarCustomer{}
	err := r.db.DB.QueryRow(`SELECT id,tenant_id,COALESCE(first_name,''),COALESCE(last_name,''),COALESCE(phone,''),COALESCE(email,''),COALESCE(line_id,''),COALESCE(address,''),COALESCE(notes,''),created_at,updated_at FROM car_customers WHERE tenant_id=$1 AND id=$2`, tenantID, id).
		Scan(&c.ID, &c.TenantID, &c.FirstName, &c.LastName, &c.Phone, &c.Email, &c.LineID, &c.Address, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) List(tenantID string) ([]*CarCustomer, error) {
	rows, err := r.db.DB.Query(`SELECT id,tenant_id,COALESCE(first_name,''),COALESCE(last_name,''),COALESCE(phone,''),COALESCE(email,''),COALESCE(line_id,''),COALESCE(address,''),COALESCE(notes,''),created_at,updated_at FROM car_customers WHERE tenant_id=$1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*CarCustomer
	for rows.Next() {
		c := &CarCustomer{}
		if err := rows.Scan(&c.ID, &c.TenantID, &c.FirstName, &c.LastName, &c.Phone, &c.Email, &c.LineID, &c.Address, &c.Notes, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func (r *Repository) Update(c *CarCustomer) error {
	c.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE car_customers SET first_name=$1,last_name=$2,phone=$3,email=$4,line_id=$5,address=$6,notes=$7,updated_at=$8 WHERE tenant_id=$9 AND id=$10`,
		c.FirstName, c.LastName, c.Phone, c.Email, c.LineID, c.Address, c.Notes, c.UpdatedAt, c.TenantID, c.ID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM car_customers WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}
