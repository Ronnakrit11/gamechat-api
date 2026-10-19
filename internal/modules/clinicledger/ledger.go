// Package clinicledger is the single place where clinic money events (course
// sales, visit payments, doctor-fee payouts) are written to the ERP ledger
// (finance_transactions + payments), so /clinic and ERP read the same numbers.
package clinicledger

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

const (
	RefCoursePurchase = "course_purchase"
	RefOPDVisit       = "opd_visit"
	RefDoctorFeePay   = "doctor_fee_payout"

	CategoryCourse    = "ขายคอร์ส"
	CategoryTreatment = "หัตถการ / ค่ารักษา"
	CategoryDoctorFee = "ค่ามือหมอ"
)

type Ledger struct {
	db *storage.Postgres
}

func New(db *storage.Postgres) *Ledger {
	return &Ledger{db: db}
}

type Income struct {
	TenantID      string
	RefType       string
	RefID         string
	Category      string
	Description   string
	CustomerName  string
	Amount        float64
	PaymentMethod string
	BankAccountID string
	CreatedBy     string
	Source        string // course | treatment | product | deposit | other
	Channel       string // walk_in | line | facebook | instagram | whatsapp | ...
	SlipURL       string
}

// SourceCategory maps a payment source to its ERP income category.
func SourceCategory(source string) string {
	switch source {
	case "course":
		return CategoryCourse
	case "treatment":
		return CategoryTreatment
	case "product":
		return "ขายสินค้า / ยา"
	case "deposit":
		return "มัดจำ"
	default:
		return "รายรับอื่นๆ"
	}
}

// categoryID returns the id of the named category, creating it when missing.
func (l *Ledger) categoryID(tenantID, name, txType, color string) string {
	var id string
	err := l.db.DB.QueryRow(`SELECT id::text FROM finance_categories WHERE tenant_id=$1 AND name=$2 AND type=$3 LIMIT 1`,
		tenantID, name, txType).Scan(&id)
	if err == nil {
		return id
	}
	id = uuid.New().String()
	if _, err := l.db.DB.Exec(`INSERT INTO finance_categories (id, tenant_id, name, type, color) VALUES ($1,$2,$3,$4,$5)`,
		id, tenantID, name, txType, color); err != nil {
		return ""
	}
	return id
}

func (l *Ledger) exists(tenantID, txType, refType, refID string) bool {
	var n int
	l.db.DB.QueryRow(`SELECT COUNT(*) FROM finance_transactions WHERE tenant_id=$1 AND type=$2 AND reference_type=$3 AND reference_id=$4`,
		tenantID, txType, refType, refID).Scan(&n)
	return n > 0
}

// RecordIncome writes real money received. Idempotent per (RefType, RefID), so
// closing a visit twice never double counts.
func (l *Ledger) RecordIncome(in Income) (string, error) {
	if in.Amount <= 0 || l.exists(in.TenantID, "income", in.RefType, in.RefID) {
		return "", nil
	}
	if in.PaymentMethod == "" {
		in.PaymentMethod = "cash"
	}
	now := time.Now()
	if in.Category == "" {
		in.Category = SourceCategory(in.Source)
	}
	catID := l.categoryID(in.TenantID, in.Category, "income", "#10b981")
	paymentID := uuid.New().String()

	receipt := fmt.Sprintf("PAY-%s-%03d", now.Format("20060102"), l.countPaymentsToday(in.TenantID, now))
	if _, err := l.db.DB.Exec(`
		INSERT INTO payments (id, tenant_id, reference_type, reference_id, customer_name, amount,
			payment_method, bank_account_id, receipt_number, notes, status, payment_date, created_by, created_at,
			source, channel, slip_url)
		VALUES ($1,$2,$3,$4,$5,$6,$7, NULLIF($8,'')::uuid, $9,$10,'completed',$11,$12,$11,$13,$14,$15)`,
		paymentID, in.TenantID, in.RefType, in.RefID, in.CustomerName, in.Amount,
		in.PaymentMethod, in.BankAccountID, receipt, in.Description, now, in.CreatedBy,
		in.Source, in.Channel, in.SlipURL); err != nil {
		return "", err
	}
	_, err := l.db.DB.Exec(`
		INSERT INTO finance_transactions (id, tenant_id, type, category_id, bank_account_id, reference_type, reference_id,
			description, amount, transaction_date, payment_method, receipt_number, created_by)
		VALUES ($1,$2,'income', NULLIF($3,'')::uuid, NULLIF($4,'')::uuid, $5,$6,$7,$8,$9,$10,$11,$12)`,
		uuid.New().String(), in.TenantID, catID, in.BankAccountID, in.RefType, in.RefID,
		in.Description, in.Amount, now.Format("2006-01-02"), in.PaymentMethod, receipt, in.CreatedBy)
	return paymentID, err
}

// RecordDoctorFeePayout writes the expense for a doctor-fee payout batch.
func (l *Ledger) RecordDoctorFeePayout(tenantID, doctorName, batchID string, amount float64, createdBy, notes string) error {
	if amount <= 0 {
		return nil
	}
	catID := l.categoryID(tenantID, CategoryDoctorFee, "expense", "#f59e0b")
	_, err := l.db.DB.Exec(`
		INSERT INTO finance_transactions (id, tenant_id, type, category_id, reference_type, reference_id,
			description, amount, transaction_date, payment_method, notes, created_by)
		VALUES ($1,$2,'expense', NULLIF($3,'')::uuid, $4,$5,$6,$7,CURRENT_DATE,'transfer',$8,$9)`,
		uuid.New().String(), tenantID, catID, RefDoctorFeePay, batchID,
		"จ่ายค่ามือหมอ "+doctorName, amount, notes, createdBy)
	return err
}

func (l *Ledger) countPaymentsToday(tenantID string, now time.Time) int {
	var n int
	l.db.DB.QueryRow(`SELECT COUNT(*)+1 FROM payments WHERE tenant_id=$1 AND receipt_number LIKE $2`,
		tenantID, "PAY-"+now.Format("20060102")+"%").Scan(&n)
	return n
}
