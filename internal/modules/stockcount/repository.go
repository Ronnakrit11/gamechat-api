package stockcount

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

func (r *Repository) Create(sc *StockCount) error {
	sc.CreatedAt = time.Now()
	sc.UpdatedAt = time.Now()
	if sc.Status == "" {
		sc.Status = "draft"
	}

	// Generate count number
	var count int
	r.db.DB.QueryRow(`SELECT COUNT(*)+1 FROM stock_counts WHERE tenant_id=$1`, sc.TenantID).Scan(&count)
	sc.CountNumber = fmt.Sprintf("SC-%s-%04d", time.Now().Format("20060102"), count)

	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO stock_counts (tenant_id, count_number, count_date, status, notes, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`
	err = tx.QueryRow(query, sc.TenantID, sc.CountNumber, sc.CountDate, sc.Status, sc.Notes, sc.CreatedBy, sc.CreatedAt, sc.UpdatedAt).Scan(&sc.ID)
	if err != nil {
		return err
	}

	// Insert items
	for i := range sc.Items {
		item := &sc.Items[i]
		item.StockCountID = sc.ID
		item.Difference = item.ActualStock - item.SystemStock

		itemQuery := `INSERT INTO stock_count_items (stock_count_id, item_id, system_stock, actual_stock, difference, notes)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
		err = tx.QueryRow(itemQuery, item.StockCountID, item.ItemID, item.SystemStock, item.ActualStock, item.Difference, item.Notes).Scan(&item.ID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *Repository) Get(tenantID, id string) (*StockCount, error) {
	sc := &StockCount{}
	query := `SELECT id, tenant_id, count_number, count_date, status, notes, created_by,
		COALESCE(completed_by,''), completed_at, created_at, updated_at
		FROM stock_counts WHERE tenant_id=$1 AND id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&sc.ID, &sc.TenantID, &sc.CountNumber, &sc.CountDate,
		&sc.Status, &sc.Notes, &sc.CreatedBy, &sc.CompletedBy, &sc.CompletedAt, &sc.CreatedAt, &sc.UpdatedAt)
	if err != nil {
		return nil, err
	}

	// Get items
	itemQuery := `SELECT sci.id, sci.stock_count_id, sci.item_id, COALESCE(i.name,''), COALESCE(i.sku,''), COALESCE(i.unit,''),
		sci.system_stock, sci.actual_stock, sci.difference, sci.notes
		FROM stock_count_items sci LEFT JOIN inventory_items i ON sci.item_id=i.id
		WHERE sci.stock_count_id=$1 ORDER BY i.name`
	rows, err := r.db.DB.Query(itemQuery, sc.ID)
	if err != nil {
		return sc, nil
	}
	defer rows.Close()
	for rows.Next() {
		item := StockCountItem{}
		rows.Scan(&item.ID, &item.StockCountID, &item.ItemID, &item.ItemName, &item.ItemSKU, &item.ItemUnit,
			&item.SystemStock, &item.ActualStock, &item.Difference, &item.Notes)
		sc.Items = append(sc.Items, item)
	}

	return sc, nil
}

func (r *Repository) List(tenantID, status string) ([]*StockCount, error) {
	query := `SELECT id, tenant_id, count_number, count_date, status, notes, created_by,
		COALESCE(completed_by,''), completed_at, created_at, updated_at
		FROM stock_counts WHERE tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2

	if status != "" {
		query += fmt.Sprintf(" AND status=$%d", idx)
		args = append(args, status)
	}
	query += " ORDER BY created_at DESC LIMIT 100"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []*StockCount
	for rows.Next() {
		sc := &StockCount{}
		if err := rows.Scan(&sc.ID, &sc.TenantID, &sc.CountNumber, &sc.CountDate, &sc.Status, &sc.Notes,
			&sc.CreatedBy, &sc.CompletedBy, &sc.CompletedAt, &sc.CreatedAt, &sc.UpdatedAt); err != nil {
			return nil, err
		}
		counts = append(counts, sc)
	}
	return counts, nil
}

func (r *Repository) Complete(tenantID, id, completedBy string) error {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update status
	now := time.Now()
	_, err = tx.Exec(`UPDATE stock_counts SET status='completed', completed_by=$1, completed_at=$2, updated_at=$2
		WHERE tenant_id=$3 AND id=$4 AND status IN ('draft','in_progress')`, completedBy, now, tenantID, id)
	if err != nil {
		return err
	}

	// Apply adjustments: update inventory_items stock based on actual_stock
	rows, err := tx.Query(`SELECT sci.item_id, sci.actual_stock, sci.system_stock, sci.difference
		FROM stock_count_items sci WHERE sci.stock_count_id=$1`, id)
	if err != nil {
		return err
	}
	defer rows.Close()

	type adj struct {
		itemID      string
		actualStock float64
		systemStock float64
		difference  float64
	}
	var adjs []adj
	for rows.Next() {
		a := adj{}
		rows.Scan(&a.itemID, &a.actualStock, &a.systemStock, &a.difference)
		adjs = append(adjs, a)
	}
	rows.Close()

	for _, a := range adjs {
		if a.difference == 0 {
			continue
		}
		// Update item stock
		_, err = tx.Exec(`UPDATE inventory_items SET current_stock=$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`,
			a.actualStock, tenantID, a.itemID)
		if err != nil {
			return err
		}
		// Record stock movement
		_, err = tx.Exec(`INSERT INTO stock_movements (tenant_id, item_id, type, quantity, unit_cost, total_cost,
			reference_type, reference_id, reason, stock_before, stock_after, created_by, created_at)
			VALUES ($1, $2, 'adjustment', $3, 0, 0, 'stock_count', $4, 'ตรวจนับสต็อก', $5, $6, $7, $8)`,
			tenantID, a.itemID, a.difference, id, a.systemStock, a.actualStock, completedBy, now)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
