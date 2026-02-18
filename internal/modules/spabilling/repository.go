package spabilling

import (
	"fmt"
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

func (r *Repository) Create(b *SpaBilling) error {
	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()

	// Generate receipt number
	dateStr := b.CreatedAt.Format("20060102")
	var count int
	r.db.DB.QueryRow(`SELECT COUNT(*) FROM spa_billing WHERE tenant_id=$1 AND receipt_number LIKE $2`, b.TenantID, "RCP-"+dateStr+"%").Scan(&count)
	b.ReceiptNumber = fmt.Sprintf("RCP-%s-%03d", dateStr, count+1)

	query := `
		INSERT INTO spa_billing (id, tenant_id, booking_id, customer_name, receipt_number, subtotal, discount_amount, discount_note,
			vat_rate, vat_amount, total, payment_method, status, notes, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, CASE WHEN $3='' THEN NULL ELSE $3::uuid END, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`
	_, err := r.db.DB.Exec(query,
		b.ID, b.TenantID, b.BookingID, b.CustomerName, b.ReceiptNumber,
		b.Subtotal, b.DiscountAmount, b.DiscountNote, b.VatRate, b.VatAmount, b.Total,
		b.PaymentMethod, b.Status, b.Notes, b.CreatedAt, b.UpdatedAt,
	)
	return err
}

func (r *Repository) AddItem(item *BillingItem) error {
	item.ID = uuid.New().String()
	item.CreatedAt = time.Now()
	query := `
		INSERT INTO spa_billing_items (id, billing_id, name, quantity, unit_price, total, created_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7)
	`
	_, err := r.db.DB.Exec(query, item.ID, item.BillingID, item.Name, item.Quantity, item.UnitPrice, item.Total, item.CreatedAt)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*SpaBilling, error) {
	query := `
		SELECT id, tenant_id, COALESCE(booking_id::text,''), customer_name, receipt_number,
			subtotal, discount_amount, COALESCE(discount_note,''), vat_rate, vat_amount, total,
			COALESCE(payment_method,'cash'), status, COALESCE(notes,''), created_at, updated_at
		FROM spa_billing WHERE id=$1 AND tenant_id=$2
	`
	b := &SpaBilling{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&b.ID, &b.TenantID, &b.BookingID, &b.CustomerName, &b.ReceiptNumber,
		&b.Subtotal, &b.DiscountAmount, &b.DiscountNote, &b.VatRate, &b.VatAmount, &b.Total,
		&b.PaymentMethod, &b.Status, &b.Notes, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Load items
	items, _ := r.ListItems(b.ID)
	b.Items = items
	return b, nil
}

func (r *Repository) ListItems(billingID string) ([]BillingItem, error) {
	query := `SELECT id, billing_id, name, quantity, unit_price, total, created_at FROM spa_billing_items WHERE billing_id=$1::uuid ORDER BY created_at ASC`
	rows, err := r.db.DB.Query(query, billingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []BillingItem
	for rows.Next() {
		var item BillingItem
		if err := rows.Scan(&item.ID, &item.BillingID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Total, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *Repository) List(tenantID string) ([]*SpaBilling, error) {
	query := `
		SELECT id, tenant_id, COALESCE(booking_id::text,''), customer_name, receipt_number,
			subtotal, discount_amount, COALESCE(discount_note,''), vat_rate, vat_amount, total,
			COALESCE(payment_method,'cash'), status, COALESCE(notes,''), created_at, updated_at
		FROM spa_billing WHERE tenant_id=$1 ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var billings []*SpaBilling
	for rows.Next() {
		b := &SpaBilling{}
		if err := rows.Scan(
			&b.ID, &b.TenantID, &b.BookingID, &b.CustomerName, &b.ReceiptNumber,
			&b.Subtotal, &b.DiscountAmount, &b.DiscountNote, &b.VatRate, &b.VatAmount, &b.Total,
			&b.PaymentMethod, &b.Status, &b.Notes, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		billings = append(billings, b)
	}
	return billings, nil
}

func (r *Repository) UpdateStatus(tenantID, id, status, paymentMethod string) error {
	query := `UPDATE spa_billing SET status=$1, payment_method=$2, updated_at=$3 WHERE id=$4 AND tenant_id=$5`
	_, err := r.db.DB.Exec(query, status, paymentMethod, time.Now(), id, tenantID)
	return err
}
