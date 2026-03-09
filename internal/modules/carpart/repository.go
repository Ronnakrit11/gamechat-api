package carpart

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements CarPartRepository.
var _ CarPartRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(p *CarPart) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	p.IsActive = true
	if p.Unit == "" {
		p.Unit = "ชิ้น"
	}
	_, err := r.db.DB.Exec(`INSERT INTO car_parts (id,tenant_id,sku,name,category,description,cost_price,selling_price,current_stock,min_stock,unit,image_url,is_active,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		p.ID, p.TenantID, p.SKU, p.Name, p.Category, p.Description, p.CostPrice, p.SellingPrice, p.CurrentStock, p.MinStock, p.Unit, p.ImageURL, p.IsActive, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*CarPart, error) {
	p := &CarPart{}
	err := r.db.DB.QueryRow(`SELECT id,tenant_id,COALESCE(sku,''),name,COALESCE(category,''),COALESCE(description,''),cost_price,selling_price,current_stock,min_stock,COALESCE(unit,'ชิ้น'),COALESCE(image_url,''),is_active,created_at,updated_at FROM car_parts WHERE tenant_id=$1 AND id=$2`, tenantID, id).
		Scan(&p.ID, &p.TenantID, &p.SKU, &p.Name, &p.Category, &p.Description, &p.CostPrice, &p.SellingPrice, &p.CurrentStock, &p.MinStock, &p.Unit, &p.ImageURL, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) List(tenantID string) ([]*CarPart, error) {
	rows, err := r.db.DB.Query(`SELECT id,tenant_id,COALESCE(sku,''),name,COALESCE(category,''),COALESCE(description,''),cost_price,selling_price,current_stock,min_stock,COALESCE(unit,'ชิ้น'),COALESCE(image_url,''),is_active,created_at,updated_at FROM car_parts WHERE tenant_id=$1 ORDER BY name`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*CarPart
	for rows.Next() {
		p := &CarPart{}
		if err := rows.Scan(&p.ID, &p.TenantID, &p.SKU, &p.Name, &p.Category, &p.Description, &p.CostPrice, &p.SellingPrice, &p.CurrentStock, &p.MinStock, &p.Unit, &p.ImageURL, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func (r *Repository) Update(p *CarPart) error {
	p.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE car_parts SET sku=$1,name=$2,category=$3,description=$4,cost_price=$5,selling_price=$6,current_stock=$7,min_stock=$8,unit=$9,image_url=$10,is_active=$11,updated_at=$12 WHERE tenant_id=$13 AND id=$14`,
		p.SKU, p.Name, p.Category, p.Description, p.CostPrice, p.SellingPrice, p.CurrentStock, p.MinStock, p.Unit, p.ImageURL, p.IsActive, p.UpdatedAt, p.TenantID, p.ID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM car_parts WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}

func (r *Repository) AdjustStock(tenantID, id string, qty float64) error {
	_, err := r.db.DB.Exec(`UPDATE car_parts SET current_stock=current_stock+$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, qty, tenantID, id)
	return err
}
