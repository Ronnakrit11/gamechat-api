package inventory

import (
	"fmt"
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// ==================== Categories ====================

func (r *Repository) CreateCategory(cat *Category) error {
	cat.CreatedAt = time.Now()
	cat.UpdatedAt = time.Now()
	query := `INSERT INTO inventory_categories (tenant_id, name, description, parent_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, NULLIF($4,''), $5, $6, $7) RETURNING id`
	return r.db.DB.QueryRow(query, cat.TenantID, cat.Name, cat.Description, cat.ParentID, cat.IsActive, cat.CreatedAt, cat.UpdatedAt).Scan(&cat.ID)
}

func (r *Repository) GetCategory(tenantID, id string) (*Category, error) {
	cat := &Category{}
	query := `SELECT id, tenant_id, name, description, COALESCE(parent_id::text,''), is_active, created_at, updated_at
		FROM inventory_categories WHERE tenant_id=$1 AND id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&cat.ID, &cat.TenantID, &cat.Name, &cat.Description, &cat.ParentID, &cat.IsActive, &cat.CreatedAt, &cat.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return cat, nil
}

func (r *Repository) UpdateCategory(cat *Category) error {
	cat.UpdatedAt = time.Now()
	query := `UPDATE inventory_categories SET name=$1, description=$2, parent_id=NULLIF($3,'')::uuid, is_active=$4, updated_at=$5
		WHERE tenant_id=$6 AND id=$7`
	_, err := r.db.DB.Exec(query, cat.Name, cat.Description, cat.ParentID, cat.IsActive, cat.UpdatedAt, cat.TenantID, cat.ID)
	return err
}

func (r *Repository) DeleteCategory(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM inventory_categories WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}

func (r *Repository) ListCategories(tenantID string) ([]*Category, error) {
	query := `SELECT id, tenant_id, name, description, COALESCE(parent_id::text,''), is_active, created_at, updated_at
		FROM inventory_categories WHERE tenant_id=$1 ORDER BY name`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cats []*Category
	for rows.Next() {
		c := &Category{}
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Name, &c.Description, &c.ParentID, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, nil
}

// ==================== Items ====================

func (r *Repository) CreateItem(item *Item) error {
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()
	query := `INSERT INTO inventory_items (tenant_id, category_id, sku, name, description, unit, cost_price, selling_price,
		current_stock, min_stock, max_stock, location, barcode, image_url, is_active, created_at, updated_at)
		VALUES ($1, NULLIF($2,'')::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17) RETURNING id`
	return r.db.DB.QueryRow(query, item.TenantID, item.CategoryID, item.SKU, item.Name, item.Description, item.Unit,
		item.CostPrice, item.SellingPrice, item.CurrentStock, item.MinStock, item.MaxStock,
		item.Location, item.Barcode, item.ImageURL, item.IsActive, item.CreatedAt, item.UpdatedAt).Scan(&item.ID)
}

func (r *Repository) GetItem(tenantID, id string) (*Item, error) {
	item := &Item{}
	query := `SELECT i.id, i.tenant_id, COALESCE(i.category_id::text,''), COALESCE(c.name,''), i.sku, i.name, i.description, i.unit,
		i.cost_price, i.selling_price, i.current_stock, i.min_stock, i.max_stock, i.location, i.barcode, i.image_url, i.is_active, i.created_at, i.updated_at
		FROM inventory_items i LEFT JOIN inventory_categories c ON i.category_id=c.id
		WHERE i.tenant_id=$1 AND i.id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&item.ID, &item.TenantID, &item.CategoryID, &item.CategoryName,
		&item.SKU, &item.Name, &item.Description, &item.Unit, &item.CostPrice, &item.SellingPrice,
		&item.CurrentStock, &item.MinStock, &item.MaxStock, &item.Location, &item.Barcode, &item.ImageURL,
		&item.IsActive, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *Repository) UpdateItem(item *Item) error {
	item.UpdatedAt = time.Now()
	query := `UPDATE inventory_items SET category_id=NULLIF($1,'')::uuid, sku=$2, name=$3, description=$4, unit=$5,
		cost_price=$6, selling_price=$7, min_stock=$8, max_stock=$9, location=$10, barcode=$11, image_url=$12, is_active=$13, updated_at=$14
		WHERE tenant_id=$15 AND id=$16`
	_, err := r.db.DB.Exec(query, item.CategoryID, item.SKU, item.Name, item.Description, item.Unit,
		item.CostPrice, item.SellingPrice, item.MinStock, item.MaxStock, item.Location, item.Barcode, item.ImageURL,
		item.IsActive, item.UpdatedAt, item.TenantID, item.ID)
	return err
}

func (r *Repository) DeleteItem(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM inventory_items WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}

func (r *Repository) ListItems(tenantID, categoryID, search string, lowStockOnly bool) ([]*Item, error) {
	query := `SELECT i.id, i.tenant_id, COALESCE(i.category_id::text,''), COALESCE(c.name,''), i.sku, i.name, i.description, i.unit,
		i.cost_price, i.selling_price, i.current_stock, i.min_stock, i.max_stock, i.location, i.barcode, i.image_url, i.is_active, i.created_at, i.updated_at
		FROM inventory_items i LEFT JOIN inventory_categories c ON i.category_id=c.id
		WHERE i.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2

	if categoryID != "" {
		query += fmt.Sprintf(" AND i.category_id=$%d", idx)
		args = append(args, categoryID)
		idx++
	}
	if search != "" {
		query += fmt.Sprintf(" AND (i.name ILIKE $%d OR i.sku ILIKE $%d OR i.barcode ILIKE $%d)", idx, idx, idx)
		args = append(args, "%"+search+"%")
		idx++
	}
	if lowStockOnly {
		query += " AND i.current_stock <= i.min_stock AND i.min_stock > 0"
	}
	query += " ORDER BY i.name"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []*Item
	for rows.Next() {
		it := &Item{}
		if err := rows.Scan(&it.ID, &it.TenantID, &it.CategoryID, &it.CategoryName, &it.SKU, &it.Name, &it.Description, &it.Unit,
			&it.CostPrice, &it.SellingPrice, &it.CurrentStock, &it.MinStock, &it.MaxStock, &it.Location, &it.Barcode, &it.ImageURL,
			&it.IsActive, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func (r *Repository) UpdateStock(tenantID, itemID string, newStock float64) error {
	_, err := r.db.DB.Exec(`UPDATE inventory_items SET current_stock=$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, newStock, tenantID, itemID)
	return err
}

func (r *Repository) GetDashboard(tenantID string) (*DashboardStats, error) {
	stats := &DashboardStats{}

	// Total items & value
	r.db.DB.QueryRow(`SELECT COUNT(*), COALESCE(SUM(current_stock * cost_price),0)
		FROM inventory_items WHERE tenant_id=$1 AND is_active=true`, tenantID).Scan(&stats.TotalItems, &stats.TotalValue)

	// Low stock count
	r.db.DB.QueryRow(`SELECT COUNT(*) FROM inventory_items WHERE tenant_id=$1 AND is_active=true AND current_stock <= min_stock AND min_stock > 0`, tenantID).Scan(&stats.LowStockCount)

	// Out of stock count
	r.db.DB.QueryRow(`SELECT COUNT(*) FROM inventory_items WHERE tenant_id=$1 AND is_active=true AND current_stock <= 0`, tenantID).Scan(&stats.OutOfStockCount)

	// Stock in/out this month
	r.db.DB.QueryRow(`SELECT COALESCE(SUM(total_cost),0) FROM stock_movements WHERE tenant_id=$1 AND type='in' AND created_at >= date_trunc('month', CURRENT_DATE)`, tenantID).Scan(&stats.TotalStockIn)
	r.db.DB.QueryRow(`SELECT COALESCE(SUM(total_cost),0) FROM stock_movements WHERE tenant_id=$1 AND type='out' AND created_at >= date_trunc('month', CURRENT_DATE)`, tenantID).Scan(&stats.TotalStockOut)

	// Low stock items
	lowRows, err := r.db.DB.Query(`SELECT i.id, i.name, i.sku, i.unit, i.current_stock, i.min_stock, COALESCE(c.name,'')
		FROM inventory_items i LEFT JOIN inventory_categories c ON i.category_id=c.id
		WHERE i.tenant_id=$1 AND i.is_active=true AND i.current_stock <= i.min_stock AND i.min_stock > 0
		ORDER BY (i.current_stock / NULLIF(i.min_stock,0)) ASC LIMIT 10`, tenantID)
	if err == nil {
		defer lowRows.Close()
		for lowRows.Next() {
			ls := LowStockItem{}
			lowRows.Scan(&ls.ID, &ls.Name, &ls.SKU, &ls.Unit, &ls.CurrentStock, &ls.MinStock, &ls.CategoryName)
			stats.LowStockItems = append(stats.LowStockItems, ls)
		}
	}

	// Top moving items (most out this month)
	topRows, err := r.db.DB.Query(`SELECT i.id, i.name, i.sku, i.unit, COALESCE(SUM(sm.quantity),0) as qty
		FROM stock_movements sm JOIN inventory_items i ON sm.item_id=i.id
		WHERE sm.tenant_id=$1 AND sm.type='out' AND sm.created_at >= date_trunc('month', CURRENT_DATE)
		GROUP BY i.id, i.name, i.sku, i.unit ORDER BY qty DESC LIMIT 10`, tenantID)
	if err == nil {
		defer topRows.Close()
		for topRows.Next() {
			tm := TopMoving{}
			topRows.Scan(&tm.ID, &tm.Name, &tm.SKU, &tm.Unit, &tm.Quantity)
			stats.TopMovingItems = append(stats.TopMovingItems, tm)
		}
	}

	return stats, nil
}
