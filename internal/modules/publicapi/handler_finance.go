package publicapi

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListFinanceTransactions GET /api/v1/finance
func (h *Handler) ListFinanceTransactions(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	txType := c.Query("type") // income or expense

	q := `SELECT id, tenant_id, COALESCE(type,''), COALESCE(category_id,''), COALESCE(amount,0),
		COALESCE(description,''), COALESCE(reference_number,''), COALESCE(transaction_date,''),
		COALESCE(status,''), created_at, updated_at
		FROM finance_transactions WHERE tenant_id=$1`
	args := []interface{}{tid}
	idx := 2
	if txType != "" {
		q += fmt.Sprintf(` AND type=$%d`, idx)
		args = append(args, txType)
		idx++
	}
	q += fmt.Sprintf(` ORDER BY transaction_date DESC, created_at DESC LIMIT $%d OFFSET $%d`, idx, idx+1)
	args = append(args, limit, offset)

	rows, err := h.db.DB.Query(q, args...)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, tp, catID, desc, ref, txDate, status string
		var amount float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &tp, &catID, &amount, &desc, &ref, &txDate, &status, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "type": tp, "categoryId": catID, "amount": amount, "description": desc,
			"referenceNumber": ref, "transactionDate": txDate, "status": status,
			"createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM finance_transactions WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetFinanceTransaction GET /api/v1/finance/:id
func (h *Handler) GetFinanceTransaction(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var tp, catID, desc, ref, txDate, status string
	var amount float64
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(type,''), COALESCE(category_id,''), COALESCE(amount,0),
		COALESCE(description,''), COALESCE(reference_number,''), COALESCE(transaction_date,''),
		COALESCE(status,''), created_at, updated_at
		FROM finance_transactions WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&tp, &catID, &amount, &desc, &ref, &txDate, &status, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Transaction not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "type": tp, "categoryId": catID, "amount": amount, "description": desc,
		"referenceNumber": ref, "transactionDate": txDate, "status": status,
		"createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateFinanceTransaction POST /api/v1/finance
func (h *Handler) CreateFinanceTransaction(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Type            string  `json:"type"`
		CategoryID      string  `json:"categoryId"`
		Amount          float64 `json:"amount"`
		Description     string  `json:"description"`
		ReferenceNumber string  `json:"referenceNumber"`
		TransactionDate string  `json:"transactionDate"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Type == "" || req.Amount == 0 {
		return respondBadRequest(c, "type and amount are required")
	}
	if req.TransactionDate == "" {
		req.TransactionDate = time.Now().Format("2006-01-02")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO finance_transactions (id, tenant_id, type, category_id, amount, description, reference_number, transaction_date, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'completed',$9,$10)`,
		id, tid, req.Type, req.CategoryID, req.Amount, req.Description, req.ReferenceNumber, req.TransactionDate, now, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "type": req.Type, "amount": req.Amount, "createdAt": now})
}

// UpdateFinanceTransaction PUT /api/v1/finance/:id
func (h *Handler) UpdateFinanceTransaction(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Type            string  `json:"type"`
		CategoryID      string  `json:"categoryId"`
		Amount          float64 `json:"amount"`
		Description     string  `json:"description"`
		ReferenceNumber string  `json:"referenceNumber"`
		TransactionDate string  `json:"transactionDate"`
		Status          string  `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	res, err := h.db.DB.Exec(`UPDATE finance_transactions SET type=$1, category_id=$2, amount=$3, description=$4,
		reference_number=$5, transaction_date=$6, status=$7, updated_at=$8 WHERE id=$9 AND tenant_id=$10`,
		req.Type, req.CategoryID, req.Amount, req.Description, req.ReferenceNumber, req.TransactionDate, req.Status, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Transaction not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteFinanceTransaction DELETE /api/v1/finance/:id
func (h *Handler) DeleteFinanceTransaction(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM finance_transactions WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}

// ListFinanceCategories GET /api/v1/finance-categories
func (h *Handler) ListFinanceCategories(c *fiber.Ctx) error {
	tid := getTenantID(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(type,''), COALESCE(description,''), is_active, created_at
		FROM finance_categories WHERE tenant_id=$1 ORDER BY name ASC`, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, tp, desc string
		var isActive bool
		var createdAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &tp, &desc, &isActive, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "name": name, "type": tp, "description": desc, "isActive": isActive, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, items)
}

// ListPayments GET /api/v1/payments
func (h *Handler) ListPayments(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(treatment_id,''), COALESCE(amount,0),
		COALESCE(payment_method,''), COALESCE(status,''), COALESCE(notes,''), created_at, updated_at
		FROM payments WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, treatmentID, method, status, notes string
		var amount float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &treatmentID, &amount, &method, &status, &notes, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "treatmentId": treatmentID, "amount": amount, "paymentMethod": method, "status": status, "notes": notes, "createdAt": createdAt, "updatedAt": updatedAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM payments WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetPayment GET /api/v1/payments/:id
func (h *Handler) GetPayment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var treatmentID, method, status, notes string
	var amount float64
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(treatment_id,''), COALESCE(amount,0), COALESCE(payment_method,''),
		COALESCE(status,''), COALESCE(notes,''), created_at, updated_at
		FROM payments WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(&treatmentID, &amount, &method, &status, &notes, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Payment not found")
	}
	return respondOK(c, fiber.Map{"id": id, "treatmentId": treatmentID, "amount": amount, "paymentMethod": method, "status": status, "notes": notes, "createdAt": createdAt, "updatedAt": updatedAt})
}

// CreatePayment POST /api/v1/payments
func (h *Handler) CreatePayment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		TreatmentID   string  `json:"treatmentId"`
		Amount        float64 `json:"amount"`
		PaymentMethod string  `json:"paymentMethod"`
		Notes         string  `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Amount == 0 {
		return respondBadRequest(c, "amount is required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO payments (id, tenant_id, treatment_id, amount, payment_method, status, notes, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,'completed',$6,$7,$8)`,
		id, tid, req.TreatmentID, req.Amount, req.PaymentMethod, req.Notes, now, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "amount": req.Amount, "status": "completed", "createdAt": now})
}

// ListBankAccounts GET /api/v1/bank-accounts
func (h *Handler) ListBankAccounts(c *fiber.Ctx) error {
	tid := getTenantID(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(bank_name,''), COALESCE(account_name,''), COALESCE(account_number,''),
		COALESCE(branch,''), COALESCE(account_type,''), is_active, created_at
		FROM bank_accounts WHERE tenant_id=$1 ORDER BY bank_name ASC`, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, bankName, accName, accNum, branch, accType string
		var isActive bool
		var createdAt time.Time
		if err := rows.Scan(&id, &tenantID, &bankName, &accName, &accNum, &branch, &accType, &isActive, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "bankName": bankName, "accountName": accName, "accountNumber": accNum, "branch": branch, "accountType": accType, "isActive": isActive, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, items)
}
