package finance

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

func (r *Repository) Create(tx *Transaction) error {
	tx.ID = uuid.New().String()
	tx.CreatedAt = time.Now()
	tx.UpdatedAt = time.Now()

	query := `
		INSERT INTO finance_transactions (id, tenant_id, type, category_id, bank_account_id,
			reference_type, reference_id, description, amount, transaction_date,
			payment_method, receipt_number, notes, created_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid,
			$3,
			CASE WHEN $4='' THEN NULL ELSE $4::uuid END,
			CASE WHEN $5='' THEN NULL ELSE $5::uuid END,
			$6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`
	_, err := r.db.DB.Exec(query,
		tx.ID, tx.TenantID, tx.Type, tx.CategoryID, tx.BankAccountID,
		tx.ReferenceType, tx.ReferenceID, tx.Description, tx.Amount, tx.TransactionDate,
		tx.PaymentMethod, tx.ReceiptNumber, tx.Notes, tx.CreatedBy, tx.CreatedAt, tx.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Transaction, error) {
	query := `
		SELECT ft.id, ft.tenant_id, ft.type,
			COALESCE(ft.category_id::text,''), COALESCE(fc.name,''), COALESCE(fc.color,''),
			COALESCE(ft.bank_account_id::text,''), COALESCE(ba.name,''),
			COALESCE(ft.reference_type,''), COALESCE(ft.reference_id,''),
			COALESCE(ft.description,''), ft.amount, ft.transaction_date,
			COALESCE(ft.payment_method,'cash'), COALESCE(ft.receipt_number,''),
			COALESCE(ft.notes,''), COALESCE(ft.created_by,''), ft.created_at, ft.updated_at
		FROM finance_transactions ft
		LEFT JOIN finance_categories fc ON ft.category_id = fc.id
		LEFT JOIN bank_accounts ba ON ft.bank_account_id = ba.id
		WHERE ft.id=$1 AND ft.tenant_id=$2
	`
	tx := &Transaction{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&tx.ID, &tx.TenantID, &tx.Type,
		&tx.CategoryID, &tx.CategoryName, &tx.CategoryColor,
		&tx.BankAccountID, &tx.BankName,
		&tx.ReferenceType, &tx.ReferenceID,
		&tx.Description, &tx.Amount, &tx.TransactionDate,
		&tx.PaymentMethod, &tx.ReceiptNumber,
		&tx.Notes, &tx.CreatedBy, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return tx, nil
}

func (r *Repository) List(tenantID, txType, startDate, endDate, categoryID string) ([]*Transaction, error) {
	query := `
		SELECT ft.id, ft.tenant_id, ft.type,
			COALESCE(ft.category_id::text,''), COALESCE(fc.name,''), COALESCE(fc.color,''),
			COALESCE(ft.bank_account_id::text,''), COALESCE(ba.name,''),
			COALESCE(ft.reference_type,''), COALESCE(ft.reference_id,''),
			COALESCE(ft.description,''), ft.amount, ft.transaction_date,
			COALESCE(ft.payment_method,'cash'), COALESCE(ft.receipt_number,''),
			COALESCE(ft.notes,''), COALESCE(ft.created_by,''), ft.created_at, ft.updated_at
		FROM finance_transactions ft
		LEFT JOIN finance_categories fc ON ft.category_id = fc.id
		LEFT JOIN bank_accounts ba ON ft.bank_account_id = ba.id
		WHERE ft.tenant_id=$1
	`
	args := []interface{}{tenantID}
	argIdx := 2

	if txType != "" {
		query += fmt.Sprintf(` AND ft.type=$%d`, argIdx)
		args = append(args, txType)
		argIdx++
	}
	if startDate != "" {
		query += fmt.Sprintf(` AND ft.transaction_date >= $%d`, argIdx)
		args = append(args, startDate)
		argIdx++
	}
	if endDate != "" {
		query += fmt.Sprintf(` AND ft.transaction_date <= $%d`, argIdx)
		args = append(args, endDate)
		argIdx++
	}
	if categoryID != "" {
		query += fmt.Sprintf(` AND ft.category_id = $%d::uuid`, argIdx)
		args = append(args, categoryID)
		argIdx++
	}

	query += ` ORDER BY ft.transaction_date DESC, ft.created_at DESC`

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []*Transaction
	for rows.Next() {
		tx := &Transaction{}
		if err := rows.Scan(
			&tx.ID, &tx.TenantID, &tx.Type,
			&tx.CategoryID, &tx.CategoryName, &tx.CategoryColor,
			&tx.BankAccountID, &tx.BankName,
			&tx.ReferenceType, &tx.ReferenceID,
			&tx.Description, &tx.Amount, &tx.TransactionDate,
			&tx.PaymentMethod, &tx.ReceiptNumber,
			&tx.Notes, &tx.CreatedBy, &tx.CreatedAt, &tx.UpdatedAt,
		); err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	return txs, nil
}

func (r *Repository) Update(tx *Transaction) error {
	tx.UpdatedAt = time.Now()
	query := `
		UPDATE finance_transactions SET type=$1,
			category_id=CASE WHEN $2='' THEN NULL ELSE $2::uuid END,
			bank_account_id=CASE WHEN $3='' THEN NULL ELSE $3::uuid END,
			reference_type=$4, reference_id=$5, description=$6, amount=$7,
			transaction_date=$8, payment_method=$9, receipt_number=$10, notes=$11, updated_at=$12
		WHERE id=$13 AND tenant_id=$14
	`
	_, err := r.db.DB.Exec(query,
		tx.Type, tx.CategoryID, tx.BankAccountID,
		tx.ReferenceType, tx.ReferenceID, tx.Description, tx.Amount,
		tx.TransactionDate, tx.PaymentMethod, tx.ReceiptNumber, tx.Notes, tx.UpdatedAt,
		tx.ID, tx.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM finance_transactions WHERE id=$1 AND tenant_id=$2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) GetSummary(tenantID, startDate, endDate string) (*Summary, error) {
	summary := &Summary{}

	// Total income & expense
	row := r.db.DB.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END), 0)
		FROM finance_transactions
		WHERE tenant_id=$1 AND transaction_date >= $2 AND transaction_date <= $3
	`, tenantID, startDate, endDate)
	row.Scan(&summary.TotalIncome, &summary.TotalExpense)
	summary.NetProfit = summary.TotalIncome - summary.TotalExpense

	// By category
	catRows, err := r.db.DB.Query(`
		SELECT COALESCE(ft.category_id::text,''), COALESCE(fc.name,'ไม่ระบุ'), COALESCE(fc.color,'#94a3b8'), ft.type, SUM(ft.amount)
		FROM finance_transactions ft
		LEFT JOIN finance_categories fc ON ft.category_id = fc.id
		WHERE ft.tenant_id=$1 AND ft.transaction_date >= $2 AND ft.transaction_date <= $3
		GROUP BY ft.category_id, fc.name, fc.color, ft.type
		ORDER BY SUM(ft.amount) DESC
	`, tenantID, startDate, endDate)
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var ct CategoryTotal
			catRows.Scan(&ct.CategoryID, &ct.CategoryName, &ct.Color, &ct.Type, &ct.Total)
			summary.ByCategory = append(summary.ByCategory, ct)
		}
	}

	// By month
	monthRows, err := r.db.DB.Query(`
		SELECT TO_CHAR(transaction_date, 'YYYY-MM'),
			COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END), 0)
		FROM finance_transactions
		WHERE tenant_id=$1 AND transaction_date >= $2 AND transaction_date <= $3
		GROUP BY TO_CHAR(transaction_date, 'YYYY-MM')
		ORDER BY TO_CHAR(transaction_date, 'YYYY-MM') ASC
	`, tenantID, startDate, endDate)
	if err == nil {
		defer monthRows.Close()
		for monthRows.Next() {
			var mt MonthlyTotal
			monthRows.Scan(&mt.Month, &mt.Income, &mt.Expense)
			mt.Net = mt.Income - mt.Expense
			summary.ByMonth = append(summary.ByMonth, mt)
		}
	}

	return summary, nil
}

func (r *Repository) GetDashboardStats(tenantID string) (*DashboardStats, error) {
	stats := &DashboardStats{}
	now := time.Now()
	today := now.Format("2006-01-02")
	monthStart := now.Format("2006-01") + "-01"
	yearStart := now.Format("2006") + "-01-01"

	// Today
	r.db.DB.QueryRow(`
		SELECT COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE 0 END),0),
			   COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END),0)
		FROM finance_transactions WHERE tenant_id=$1 AND transaction_date=$2
	`, tenantID, today).Scan(&stats.TodayIncome, &stats.TodayExpense)

	// Month
	r.db.DB.QueryRow(`
		SELECT COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE 0 END),0),
			   COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END),0)
		FROM finance_transactions WHERE tenant_id=$1 AND transaction_date >= $2
	`, tenantID, monthStart).Scan(&stats.MonthIncome, &stats.MonthExpense)
	stats.MonthNet = stats.MonthIncome - stats.MonthExpense

	// Year
	r.db.DB.QueryRow(`
		SELECT COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE 0 END),0),
			   COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END),0)
		FROM finance_transactions WHERE tenant_id=$1 AND transaction_date >= $2
	`, tenantID, yearStart).Scan(&stats.YearIncome, &stats.YearExpense)
	stats.YearNet = stats.YearIncome - stats.YearExpense

	// Recent transactions (last 10)
	stats.RecentTransactions, _ = r.List(tenantID, "", "", "", "")
	if len(stats.RecentTransactions) > 10 {
		stats.RecentTransactions = stats.RecentTransactions[:10]
	}

	// Monthly trend (last 6 months)
	sixMonthsAgo := now.AddDate(0, -5, 0).Format("2006-01") + "-01"
	monthRows, err := r.db.DB.Query(`
		SELECT TO_CHAR(transaction_date, 'YYYY-MM'),
			COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END), 0)
		FROM finance_transactions
		WHERE tenant_id=$1 AND transaction_date >= $2
		GROUP BY TO_CHAR(transaction_date, 'YYYY-MM')
		ORDER BY TO_CHAR(transaction_date, 'YYYY-MM') ASC
	`, tenantID, sixMonthsAgo)
	if err == nil {
		defer monthRows.Close()
		for monthRows.Next() {
			var mt MonthlyTotal
			monthRows.Scan(&mt.Month, &mt.Income, &mt.Expense)
			mt.Net = mt.Income - mt.Expense
			stats.MonthlyTrend = append(stats.MonthlyTrend, mt)
		}
	}

	stats.IncomeBySource = r.labelTotals(`
		SELECT COALESCE(fc.name,'ไม่ระบุ'), SUM(ft.amount) FROM finance_transactions ft
		LEFT JOIN finance_categories fc ON ft.category_id = fc.id
		WHERE ft.tenant_id=$1 AND ft.type='income' AND ft.transaction_date >= $2
		GROUP BY fc.name ORDER BY SUM(ft.amount) DESC`, tenantID, monthStart)
	stats.IncomeByMethod = r.labelTotals(`
		SELECT COALESCE(NULLIF(payment_method,''),'cash'), SUM(amount) FROM finance_transactions
		WHERE tenant_id=$1 AND type='income' AND transaction_date >= $2
		GROUP BY 1 ORDER BY SUM(amount) DESC`, tenantID, monthStart)
	stats.ExpenseByCategory = r.labelTotals(`
		SELECT COALESCE(fc.name,'ไม่ระบุ'), SUM(ft.amount) FROM finance_transactions ft
		LEFT JOIN finance_categories fc ON ft.category_id = fc.id
		WHERE ft.tenant_id=$1 AND ft.type='expense' AND ft.transaction_date >= $2
		GROUP BY fc.name ORDER BY SUM(ft.amount) DESC`, tenantID, monthStart)

	r.db.DB.QueryRow(`
		SELECT
		 (SELECT COALESCE(SUM(doctor_fee),0) FROM course_usage_logs WHERE tenant_id=$1 AND fee_status='pending') +
		 (SELECT COALESCE(SUM(doctor_fee),0) FROM opd_visits WHERE tenant_id=$1 AND status='completed' AND doctor_fee_status='pending')
	`, tenantID).Scan(&stats.PendingDoctorFee)

	return stats, nil
}

func (r *Repository) labelTotals(query string, args ...interface{}) []LabelTotal {
	out := []LabelTotal{}
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var lt LabelTotal
		if rows.Scan(&lt.Label, &lt.Total) == nil {
			out = append(out, lt)
		}
	}
	return out
}
