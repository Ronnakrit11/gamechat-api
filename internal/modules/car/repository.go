package car

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements CarRepository.
var _ CarRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(c *Car) error {
	c.ID = uuid.New().String()
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()
	if c.Status == "" {
		c.Status = "available"
	}
	query := `INSERT INTO cars (id,tenant_id,showroom_id,brand,model,year,color,license_plate,vin,mileage,engine_size,fuel_type,transmission,cost_price,selling_price,status,image_url,description,notes,created_at,updated_at)
		VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`
	_, err := r.db.DB.Exec(query, c.ID, c.TenantID, c.ShowroomID, c.Brand, c.Model, c.Year, c.Color, c.LicensePlate, c.VIN, c.Mileage, c.EngineSize, c.FuelType, c.Transmission, c.CostPrice, c.SellingPrice, c.Status, c.ImageURL, c.Description, c.Notes, c.CreatedAt, c.UpdatedAt)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Car, error) {
	c := &Car{}
	query := `SELECT c.id,c.tenant_id,COALESCE(c.showroom_id::text,''),COALESCE(s.name,''),c.brand,c.model,c.year,COALESCE(c.color,''),COALESCE(c.license_plate,''),COALESCE(c.vin,''),c.mileage,COALESCE(c.engine_size,''),COALESCE(c.fuel_type,''),COALESCE(c.transmission,''),c.cost_price,c.selling_price,c.status,COALESCE(c.image_url,''),COALESCE(c.description,''),COALESCE(c.notes,''),c.created_at,c.updated_at
		FROM cars c LEFT JOIN showrooms s ON c.showroom_id=s.id WHERE c.tenant_id=$1 AND c.id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&c.ID, &c.TenantID, &c.ShowroomID, &c.ShowroomName, &c.Brand, &c.Model, &c.Year, &c.Color, &c.LicensePlate, &c.VIN, &c.Mileage, &c.EngineSize, &c.FuelType, &c.Transmission, &c.CostPrice, &c.SellingPrice, &c.Status, &c.ImageURL, &c.Description, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) List(tenantID, status, brand string) ([]*Car, error) {
	query := `SELECT c.id,c.tenant_id,COALESCE(c.showroom_id::text,''),COALESCE(s.name,''),c.brand,c.model,c.year,COALESCE(c.color,''),COALESCE(c.license_plate,''),COALESCE(c.vin,''),c.mileage,COALESCE(c.engine_size,''),COALESCE(c.fuel_type,''),COALESCE(c.transmission,''),c.cost_price,c.selling_price,c.status,COALESCE(c.image_url,''),COALESCE(c.description,''),COALESCE(c.notes,''),c.created_at,c.updated_at
		FROM cars c LEFT JOIN showrooms s ON c.showroom_id=s.id WHERE c.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if status != "" {
		query += fmt.Sprintf(" AND c.status=$%d", idx)
		args = append(args, status)
		idx++
	}
	if brand != "" {
		query += fmt.Sprintf(" AND c.brand ILIKE $%d", idx)
		args = append(args, "%"+brand+"%")
		idx++
	}
	query += " ORDER BY c.created_at DESC LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*Car
	for rows.Next() {
		c := &Car{}
		if err := rows.Scan(&c.ID, &c.TenantID, &c.ShowroomID, &c.ShowroomName, &c.Brand, &c.Model, &c.Year, &c.Color, &c.LicensePlate, &c.VIN, &c.Mileage, &c.EngineSize, &c.FuelType, &c.Transmission, &c.CostPrice, &c.SellingPrice, &c.Status, &c.ImageURL, &c.Description, &c.Notes, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func (r *Repository) Update(c *Car) error {
	c.UpdatedAt = time.Now()
	query := `UPDATE cars SET showroom_id=NULLIF($1,'')::uuid,brand=$2,model=$3,year=$4,color=$5,license_plate=$6,vin=$7,mileage=$8,engine_size=$9,fuel_type=$10,transmission=$11,cost_price=$12,selling_price=$13,status=$14,image_url=$15,description=$16,notes=$17,updated_at=$18 WHERE tenant_id=$19 AND id=$20`
	_, err := r.db.DB.Exec(query, c.ShowroomID, c.Brand, c.Model, c.Year, c.Color, c.LicensePlate, c.VIN, c.Mileage, c.EngineSize, c.FuelType, c.Transmission, c.CostPrice, c.SellingPrice, c.Status, c.ImageURL, c.Description, c.Notes, c.UpdatedAt, c.TenantID, c.ID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM cars WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}

func (r *Repository) UpdateStatus(tenantID, id, status string) error {
	_, err := r.db.DB.Exec(`UPDATE cars SET status=$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, status, tenantID, id)
	return err
}
