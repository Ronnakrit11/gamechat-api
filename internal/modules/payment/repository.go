package payment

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

func (r *Repository) Create(p *Payment) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	if p.PaymentDate.IsZero() {
		p.PaymentDate = time.Now()
	}
	if p.Status == "" {
		p.Status = "completed"
	}
	if p.PaymentMethod == "" {
		p.PaymentMethod = "cash"
	}

	// Generate receipt number
	dateStr := p.PaymentDate.Format("20060102")
	var count int
	r.db.DB.QueryRow(`SELECT COUNT(*) FROM payments WHERE tenant_id=$1 AND receipt_number LIKE $2`, p.TenantID, "PAY-"+dateStr+"%").Scan(&count)
	p.ReceiptNumber = fmt.Sprintf("PAY-%s-%03d", dateStr, count+1)

	query := `
		INSERT INTO payments (id, tenant_id, reference_type, reference_id, customer_name, amount,
			payment_method, bank_account_id, receipt_number, notes, status, payment_date, created_by, created_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7,
			CASE WHEN $8='' THEN NULL ELSE $8::uuid END,
			$9, $10, $11, $12, $13, $14)
	`
	_, err := r.db.DB.Exec(query,
		p.ID, p.TenantID, p.ReferenceType, p.ReferenceID, p.CustomerName, p.Amount,
		p.PaymentMethod, p.BankAccountID,
		p.ReceiptNumber, p.Notes, p.Status, p.PaymentDate, p.CreatedBy, p.CreatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Payment, error) {
	query := `
		SELECT p.id, p.tenant_id, COALESCE(p.reference_type,''), COALESCE(p.reference_id,''),
			COALESCE(p.customer_name,''), p.amount, COALESCE(p.payment_method,'cash'),
			COALESCE(p.bank_account_id::text,''), COALESCE(ba.name,''),
			COALESCE(p.receipt_number,''), COALESCE(p.notes,''), COALESCE(p.status,'completed'),
			p.payment_date, COALESCE(p.created_by,''), p.created_at,
			COALESCE(p.source,''), COALESCE(p.channel,''), COALESCE(p.slip_url,'')
		FROM payments p
		LEFT JOIN bank_accounts ba ON p.bank_account_id = ba.id
		WHERE p.id=$1 AND p.tenant_id=$2
	`
	p := &Payment{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&p.ID, &p.TenantID, &p.ReferenceType, &p.ReferenceID,
		&p.CustomerName, &p.Amount, &p.PaymentMethod,
		&p.BankAccountID, &p.BankName,
		&p.ReceiptNumber, &p.Notes, &p.Status,
		&p.PaymentDate, &p.CreatedBy, &p.CreatedAt,
		&p.Source, &p.Channel, &p.SlipURL,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) List(tenantID, startDate, endDate, method string) ([]*Payment, error) {
	query := `
		SELECT p.id, p.tenant_id, COALESCE(p.reference_type,''), COALESCE(p.reference_id,''),
			COALESCE(p.customer_name,''), p.amount, COALESCE(p.payment_method,'cash'),
			COALESCE(p.bank_account_id::text,''), COALESCE(ba.name,''),
			COALESCE(p.receipt_number,''), COALESCE(p.notes,''), COALESCE(p.status,'completed'),
			p.payment_date, COALESCE(p.created_by,''), p.created_at,
			COALESCE(p.source,''), COALESCE(p.channel,''), COALESCE(p.slip_url,'')
		FROM payments p
		LEFT JOIN bank_accounts ba ON p.bank_account_id = ba.id
		WHERE p.tenant_id=$1
	`
	args := []interface{}{tenantID}
	argIdx := 2

	if startDate != "" {
		query += fmt.Sprintf(` AND p.payment_date >= $%d`, argIdx)
		args = append(args, startDate)
		argIdx++
	}
	if endDate != "" {
		query += fmt.Sprintf(` AND p.payment_date < ($%d::date + interval '1 day')`, argIdx)
		args = append(args, endDate)
		argIdx++
	}
	if method != "" {
		query += fmt.Sprintf(` AND p.payment_method = $%d`, argIdx)
		args = append(args, method)
		argIdx++
	}

	query += ` ORDER BY p.payment_date DESC, p.created_at DESC`

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*Payment
	for rows.Next() {
		p := &Payment{}
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.ReferenceType, &p.ReferenceID,
			&p.CustomerName, &p.Amount, &p.PaymentMethod,
			&p.BankAccountID, &p.BankName,
			&p.ReceiptNumber, &p.Notes, &p.Status,
			&p.PaymentDate, &p.CreatedBy, &p.CreatedAt,
			&p.Source, &p.Channel, &p.SlipURL,
		); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	return payments, nil
}

func (r *Repository) GetDailySettlement(tenantID, date string) (*DailySettlement, error) {
	ds := &DailySettlement{}

	// Try to get existing settlement
	err := r.db.DB.QueryRow(`
		SELECT id, tenant_id, settlement_date, cash_total, transfer_total, credit_card_total,
			qr_total, other_total, grand_total, COALESCE(notes,''), status,
			COALESCE(closed_by,''), closed_at, created_at, updated_at
		FROM daily_settlements WHERE tenant_id=$1 AND settlement_date=$2
	`, tenantID, date).Scan(
		&ds.ID, &ds.TenantID, &ds.SettlementDate, &ds.CashTotal, &ds.TransferTotal,
		&ds.CreditCardTotal, &ds.QRTotal, &ds.OtherTotal, &ds.GrandTotal,
		&ds.Notes, &ds.Status, &ds.ClosedBy, &ds.ClosedAt, &ds.CreatedAt, &ds.UpdatedAt,
	)

	if err != nil {
		// Calculate from payments
		ds.TenantID = tenantID
		ds.SettlementDate = date
		ds.Status = "open"

		r.db.DB.QueryRow(`
			SELECT
				COALESCE(SUM(CASE WHEN payment_method='cash' THEN amount ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN payment_method='transfer' THEN amount ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN payment_method='credit_card' THEN amount ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN payment_method='qr' THEN amount ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN payment_method NOT IN ('cash','transfer','credit_card','qr') THEN amount ELSE 0 END), 0),
				COALESCE(SUM(amount), 0)
			FROM payments
			WHERE tenant_id=$1 AND payment_date::date=$2 AND status='completed'
		`, tenantID, date).Scan(
			&ds.CashTotal, &ds.TransferTotal, &ds.CreditCardTotal,
			&ds.QRTotal, &ds.OtherTotal, &ds.GrandTotal,
		)
	}

	return ds, nil
}

func (r *Repository) CloseSettlement(tenantID, date, closedBy, notes string) (*DailySettlement, error) {
	ds, _ := r.GetDailySettlement(tenantID, date)

	now := time.Now()
	if ds.ID == "" {
		// Create new
		ds.ID = uuid.New().String()
		ds.CreatedAt = now
		ds.UpdatedAt = now
		ds.Status = "closed"
		ds.ClosedBy = closedBy
		ds.ClosedAt = &now
		ds.Notes = notes

		_, err := r.db.DB.Exec(`
			INSERT INTO daily_settlements (id, tenant_id, settlement_date, cash_total, transfer_total,
				credit_card_total, qr_total, other_total, grand_total, notes, status, closed_by, closed_at, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, 'closed', $11, $12, $13, $14)
		`, ds.ID, tenantID, date, ds.CashTotal, ds.TransferTotal,
			ds.CreditCardTotal, ds.QRTotal, ds.OtherTotal, ds.GrandTotal,
			notes, closedBy, now, now, now,
		)
		if err != nil {
			return nil, err
		}
	} else {
		// Update existing
		ds.Status = "closed"
		ds.ClosedBy = closedBy
		ds.ClosedAt = &now
		ds.Notes = notes
		ds.UpdatedAt = now

		_, err := r.db.DB.Exec(`
			UPDATE daily_settlements SET status='closed', closed_by=$1, closed_at=$2, notes=$3, updated_at=$4
			WHERE id=$5 AND tenant_id=$6
		`, closedBy, now, notes, now, ds.ID, tenantID)
		if err != nil {
			return nil, err
		}
	}

	return ds, nil
}
