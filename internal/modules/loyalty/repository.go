package loyalty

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

// ==================== Tiers ====================

func (r *Repository) CreateTier(t *Tier) error {
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
	query := `INSERT INTO crm_loyalty_tiers (tenant_id, name, min_points, discount_percent, points_multiplier, color, benefits, sort_order, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`
	return r.db.DB.QueryRow(query, t.TenantID, t.Name, t.MinPoints, t.DiscountPercent, t.PointsMultiplier, t.Color, t.Benefits, t.SortOrder, t.CreatedAt, t.UpdatedAt).Scan(&t.ID)
}

func (r *Repository) GetTier(tenantID, id string) (*Tier, error) {
	t := &Tier{}
	query := `SELECT id, tenant_id, name, min_points, discount_percent, points_multiplier, color, benefits, sort_order, created_at, updated_at
		FROM crm_loyalty_tiers WHERE tenant_id=$1 AND id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&t.ID, &t.TenantID, &t.Name, &t.MinPoints, &t.DiscountPercent, &t.PointsMultiplier, &t.Color, &t.Benefits, &t.SortOrder, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *Repository) UpdateTier(t *Tier) error {
	t.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE crm_loyalty_tiers SET name=$1, min_points=$2, discount_percent=$3, points_multiplier=$4, color=$5, benefits=$6, sort_order=$7, updated_at=$8
		WHERE tenant_id=$9 AND id=$10`, t.Name, t.MinPoints, t.DiscountPercent, t.PointsMultiplier, t.Color, t.Benefits, t.SortOrder, t.UpdatedAt, t.TenantID, t.ID)
	return err
}

func (r *Repository) DeleteTier(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM crm_loyalty_tiers WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}

func (r *Repository) ListTiers(tenantID string) ([]*Tier, error) {
	query := `SELECT t.id, t.tenant_id, t.name, t.min_points, t.discount_percent, t.points_multiplier, t.color, t.benefits, t.sort_order, t.created_at, t.updated_at,
		COALESCE((SELECT COUNT(*) FROM crm_customers c WHERE c.tenant_id=t.tenant_id AND c.loyalty_tier=t.name),0)
		FROM crm_loyalty_tiers t WHERE t.tenant_id=$1 ORDER BY t.sort_order, t.min_points`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tiers []*Tier
	for rows.Next() {
		t := &Tier{}
		if err := rows.Scan(&t.ID, &t.TenantID, &t.Name, &t.MinPoints, &t.DiscountPercent, &t.PointsMultiplier, &t.Color, &t.Benefits, &t.SortOrder, &t.CreatedAt, &t.UpdatedAt, &t.MemberCount); err != nil {
			return nil, err
		}
		tiers = append(tiers, t)
	}
	return tiers, nil
}

// ==================== Point Transactions ====================

func (r *Repository) EarnPoints(tenantID, customerID string, points int, refType, refID, description, createdBy string) (*PointTransaction, error) {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Update customer points
	var newBalance int
	err = tx.QueryRow(`UPDATE crm_customers SET loyalty_points=loyalty_points+$1, updated_at=NOW()
		WHERE tenant_id=$2 AND id=$3 RETURNING loyalty_points`, points, tenantID, customerID).Scan(&newBalance)
	if err != nil {
		return nil, fmt.Errorf("customer not found: %w", err)
	}

	// Insert transaction
	pt := &PointTransaction{
		TenantID: tenantID, CustomerID: customerID, Type: "earn", Points: points,
		BalanceAfter: newBalance, ReferenceType: refType, ReferenceID: refID,
		Description: description, CreatedBy: createdBy, CreatedAt: time.Now(),
	}
	err = tx.QueryRow(`INSERT INTO crm_loyalty_transactions (tenant_id, customer_id, type, points, balance_after, reference_type, reference_id, description, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		pt.TenantID, pt.CustomerID, pt.Type, pt.Points, pt.BalanceAfter, pt.ReferenceType, pt.ReferenceID, pt.Description, pt.CreatedBy, pt.CreatedAt).Scan(&pt.ID)
	if err != nil {
		return nil, err
	}

	// Auto-upgrade tier
	r.autoUpgradeTier(tenantID, customerID, newBalance)

	return pt, tx.Commit()
}

func (r *Repository) RedeemPoints(tenantID, customerID string, points int, description, createdBy string) (*PointTransaction, error) {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Check and update
	var newBalance int
	err = tx.QueryRow(`UPDATE crm_customers SET loyalty_points=loyalty_points-$1, updated_at=NOW()
		WHERE tenant_id=$2 AND id=$3 AND loyalty_points>=$1 RETURNING loyalty_points`, points, tenantID, customerID).Scan(&newBalance)
	if err != nil {
		return nil, fmt.Errorf("insufficient points or customer not found")
	}

	pt := &PointTransaction{
		TenantID: tenantID, CustomerID: customerID, Type: "redeem", Points: -points,
		BalanceAfter: newBalance, Description: description, CreatedBy: createdBy, CreatedAt: time.Now(),
	}
	err = tx.QueryRow(`INSERT INTO crm_loyalty_transactions (tenant_id, customer_id, type, points, balance_after, description, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		pt.TenantID, pt.CustomerID, pt.Type, pt.Points, pt.BalanceAfter, pt.Description, pt.CreatedBy, pt.CreatedAt).Scan(&pt.ID)
	if err != nil {
		return nil, err
	}

	return pt, tx.Commit()
}

func (r *Repository) AdjustPoints(tenantID, customerID string, points int, description, createdBy string) (*PointTransaction, error) {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var newBalance int
	err = tx.QueryRow(`UPDATE crm_customers SET loyalty_points=loyalty_points+$1, updated_at=NOW()
		WHERE tenant_id=$2 AND id=$3 RETURNING loyalty_points`, points, tenantID, customerID).Scan(&newBalance)
	if err != nil {
		return nil, err
	}

	pt := &PointTransaction{
		TenantID: tenantID, CustomerID: customerID, Type: "adjust", Points: points,
		BalanceAfter: newBalance, Description: description, CreatedBy: createdBy, CreatedAt: time.Now(),
	}
	err = tx.QueryRow(`INSERT INTO crm_loyalty_transactions (tenant_id, customer_id, type, points, balance_after, description, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		pt.TenantID, pt.CustomerID, pt.Type, pt.Points, pt.BalanceAfter, pt.Description, pt.CreatedBy, pt.CreatedAt).Scan(&pt.ID)
	if err != nil {
		return nil, err
	}

	r.autoUpgradeTier(tenantID, customerID, newBalance)
	return pt, tx.Commit()
}

func (r *Repository) ListTransactions(tenantID, customerID, txType string) ([]*PointTransaction, error) {
	query := `SELECT lt.id, lt.tenant_id, lt.customer_id, COALESCE(c.first_name||' '||c.last_name,''),
		lt.type, lt.points, lt.balance_after, lt.reference_type, lt.reference_id, lt.description, lt.created_by, lt.created_at
		FROM crm_loyalty_transactions lt LEFT JOIN crm_customers c ON lt.customer_id=c.id
		WHERE lt.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2

	if customerID != "" {
		query += fmt.Sprintf(" AND lt.customer_id=$%d", idx)
		args = append(args, customerID)
		idx++
	}
	if txType != "" {
		query += fmt.Sprintf(" AND lt.type=$%d", idx)
		args = append(args, txType)
		idx++
	}
	query += " ORDER BY lt.created_at DESC LIMIT 200"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var txs []*PointTransaction
	for rows.Next() {
		pt := &PointTransaction{}
		if err := rows.Scan(&pt.ID, &pt.TenantID, &pt.CustomerID, &pt.CustomerName,
			&pt.Type, &pt.Points, &pt.BalanceAfter, &pt.ReferenceType, &pt.ReferenceID, &pt.Description, &pt.CreatedBy, &pt.CreatedAt); err != nil {
			return nil, err
		}
		txs = append(txs, pt)
	}
	return txs, nil
}

// autoUpgradeTier checks and upgrades customer tier based on total points earned
func (r *Repository) autoUpgradeTier(tenantID, customerID string, currentPoints int) {
	// Get highest qualifying tier
	var tierName string
	row := r.db.DB.QueryRow(`SELECT name FROM crm_loyalty_tiers WHERE tenant_id=$1 AND min_points<=$2 ORDER BY min_points DESC LIMIT 1`, tenantID, currentPoints)
	if row.Scan(&tierName) == nil && tierName != "" {
		r.db.DB.Exec(`UPDATE crm_customers SET loyalty_tier=$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, tierName, tenantID, customerID)
	}
}
