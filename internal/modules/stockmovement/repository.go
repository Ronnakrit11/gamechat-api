package stockmovement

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

func (r *Repository) Create(m *Movement) error {
	m.CreatedAt = time.Now()
	m.TotalCost = m.Quantity * m.UnitCost

	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Get current stock
	var currentStock float64
	err = tx.QueryRow(`SELECT current_stock FROM inventory_items WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, m.TenantID, m.ItemID).Scan(&currentStock)
	if err != nil {
		return fmt.Errorf("item not found: %w", err)
	}

	m.StockBefore = currentStock
	switch m.Type {
	case "in":
		m.StockAfter = currentStock + m.Quantity
	case "out":
		m.StockAfter = currentStock - m.Quantity
	case "adjustment":
		m.StockAfter = m.Quantity // adjustment sets absolute value
		m.Quantity = m.Quantity - currentStock
	default:
		return fmt.Errorf("invalid movement type: %s", m.Type)
	}

	// Insert movement
	query := `INSERT INTO stock_movements (tenant_id, item_id, type, quantity, unit_cost, total_cost,
		reference_type, reference_id, lot_number, expiry_date, supplier, reason, notes,
		stock_before, stock_after, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NULLIF($10,'')::date,$11,$12,$13,$14,$15,$16,$17) RETURNING id`
	err = tx.QueryRow(query, m.TenantID, m.ItemID, m.Type, m.Quantity, m.UnitCost, m.TotalCost,
		m.ReferenceType, m.ReferenceID, m.LotNumber, m.ExpiryDate, m.Supplier, m.Reason, m.Notes,
		m.StockBefore, m.StockAfter, m.CreatedBy, m.CreatedAt).Scan(&m.ID)
	if err != nil {
		return err
	}

	// Update item stock
	_, err = tx.Exec(`UPDATE inventory_items SET current_stock=$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, m.StockAfter, m.TenantID, m.ItemID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) Get(tenantID, id string) (*Movement, error) {
	m := &Movement{}
	query := `SELECT sm.id, sm.tenant_id, sm.item_id, COALESCE(i.name,''), COALESCE(i.sku,''), COALESCE(i.unit,''),
		sm.type, sm.quantity, sm.unit_cost, sm.total_cost, sm.reference_type, sm.reference_id,
		sm.lot_number, COALESCE(sm.expiry_date::text,''), sm.supplier, sm.reason, sm.notes,
		sm.stock_before, sm.stock_after, sm.created_by, sm.created_at
		FROM stock_movements sm LEFT JOIN inventory_items i ON sm.item_id=i.id
		WHERE sm.tenant_id=$1 AND sm.id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&m.ID, &m.TenantID, &m.ItemID, &m.ItemName, &m.ItemSKU, &m.ItemUnit,
		&m.Type, &m.Quantity, &m.UnitCost, &m.TotalCost, &m.ReferenceType, &m.ReferenceID,
		&m.LotNumber, &m.ExpiryDate, &m.Supplier, &m.Reason, &m.Notes,
		&m.StockBefore, &m.StockAfter, &m.CreatedBy, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *Repository) List(tenantID, itemID, movType, startDate, endDate string) ([]*Movement, error) {
	query := `SELECT sm.id, sm.tenant_id, sm.item_id, COALESCE(i.name,''), COALESCE(i.sku,''), COALESCE(i.unit,''),
		sm.type, sm.quantity, sm.unit_cost, sm.total_cost, sm.reference_type, sm.reference_id,
		sm.lot_number, COALESCE(sm.expiry_date::text,''), sm.supplier, sm.reason, sm.notes,
		sm.stock_before, sm.stock_after, sm.created_by, sm.created_at
		FROM stock_movements sm LEFT JOIN inventory_items i ON sm.item_id=i.id
		WHERE sm.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2

	if itemID != "" {
		query += fmt.Sprintf(" AND sm.item_id=$%d", idx)
		args = append(args, itemID)
		idx++
	}
	if movType != "" {
		query += fmt.Sprintf(" AND sm.type=$%d", idx)
		args = append(args, movType)
		idx++
	}
	if startDate != "" {
		query += fmt.Sprintf(" AND sm.created_at >= $%d::date", idx)
		args = append(args, startDate)
		idx++
	}
	if endDate != "" {
		query += fmt.Sprintf(" AND sm.created_at < ($%d::date + interval '1 day')", idx)
		args = append(args, endDate)
		idx++
	}
	query += " ORDER BY sm.created_at DESC LIMIT 500"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movements []*Movement
	for rows.Next() {
		m := &Movement{}
		if err := rows.Scan(&m.ID, &m.TenantID, &m.ItemID, &m.ItemName, &m.ItemSKU, &m.ItemUnit,
			&m.Type, &m.Quantity, &m.UnitCost, &m.TotalCost, &m.ReferenceType, &m.ReferenceID,
			&m.LotNumber, &m.ExpiryDate, &m.Supplier, &m.Reason, &m.Notes,
			&m.StockBefore, &m.StockAfter, &m.CreatedBy, &m.CreatedAt); err != nil {
			return nil, err
		}
		movements = append(movements, m)
	}
	return movements, nil
}
