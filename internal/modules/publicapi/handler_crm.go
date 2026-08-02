package publicapi

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListCRMCustomers GET /api/v1/crm-customers
func (h *Handler) ListCRMCustomers(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(email,''), COALESCE(phone,''),
		COALESCE(segment_id,''), COALESCE(tier_id,''), COALESCE(loyalty_points,0), COALESCE(total_spent,0),
		COALESCE(visit_count,0), created_at, updated_at
		FROM crm_customers WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, email, phone, segID, tierID string
		var points, visits int
		var spent float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &email, &phone, &segID, &tierID, &points, &spent, &visits, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "name": name, "email": email, "phone": phone,
			"segmentId": segID, "tierId": tierID, "loyaltyPoints": points,
			"totalSpent": spent, "visitCount": visits, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM crm_customers WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetCRMCustomer GET /api/v1/crm-customers/:id
func (h *Handler) GetCRMCustomer(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var name, email, phone, segID, tierID string
	var points, visits int
	var spent float64
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(name,''), COALESCE(email,''), COALESCE(phone,''),
		COALESCE(segment_id,''), COALESCE(tier_id,''), COALESCE(loyalty_points,0), COALESCE(total_spent,0),
		COALESCE(visit_count,0), created_at, updated_at
		FROM crm_customers WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&name, &email, &phone, &segID, &tierID, &points, &spent, &visits, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "CRM Customer not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "name": name, "email": email, "phone": phone,
		"segmentId": segID, "tierId": tierID, "loyaltyPoints": points,
		"totalSpent": spent, "visitCount": visits, "createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateCRMCustomer POST /api/v1/crm-customers
func (h *Handler) CreateCRMCustomer(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Name      string `json:"name"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
		SegmentID string `json:"segmentId"`
		TierID    string `json:"tierId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Name == "" {
		return respondBadRequest(c, "name is required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO crm_customers (id, tenant_id, name, email, phone, segment_id, tier_id, loyalty_points, total_spent, visit_count, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,0,0,0,$8,$9)`,
		id, tid, req.Name, req.Email, req.Phone, req.SegmentID, req.TierID, now, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "name": req.Name, "createdAt": now})
}

// UpdateCRMCustomer PUT /api/v1/crm-customers/:id
func (h *Handler) UpdateCRMCustomer(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Name      string `json:"name"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
		SegmentID string `json:"segmentId"`
		TierID    string `json:"tierId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	res, err := h.db.DB.Exec(`UPDATE crm_customers SET name=$1, email=$2, phone=$3, segment_id=$4, tier_id=$5, updated_at=$6 WHERE id=$7 AND tenant_id=$8`,
		req.Name, req.Email, req.Phone, req.SegmentID, req.TierID, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "CRM Customer not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteCRMCustomer DELETE /api/v1/crm-customers/:id
func (h *Handler) DeleteCRMCustomer(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM crm_customers WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}

// ListCRMSegments GET /api/v1/crm-segments
func (h *Handler) ListCRMSegments(c *fiber.Ctx) error {
	tid := getTenantID(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(description,''), COALESCE(color,''), created_at
		FROM crm_segments WHERE tenant_id=$1 ORDER BY name ASC`, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, desc, color string
		var createdAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &desc, &color, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "name": name, "description": desc, "color": color, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, items)
}

// ListCRMActivities GET /api/v1/crm-activities
func (h *Handler) ListCRMActivities(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	customerID := c.Query("customerId")
	q := `SELECT id, tenant_id, COALESCE(customer_id,''), COALESCE(type,''), COALESCE(description,''), COALESCE(metadata,'{}'), created_at
		FROM crm_activities WHERE tenant_id=$1`
	args := []interface{}{tid}
	if customerID != "" {
		q += ` AND customer_id=$2 ORDER BY created_at DESC LIMIT $3 OFFSET $4`
		args = append(args, customerID, limit, offset)
	} else {
		q += ` ORDER BY created_at DESC LIMIT $2 OFFSET $3`
		args = append(args, limit, offset)
	}
	rows, err := h.db.DB.Query(q, args...)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, custID, tp, desc, meta string
		var createdAt time.Time
		if err := rows.Scan(&id, &tenantID, &custID, &tp, &desc, &meta, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "customerId": custID, "type": tp, "description": desc, "metadata": meta, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, items)
}

// CreateCRMActivity POST /api/v1/crm-activities
func (h *Handler) CreateCRMActivity(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		CustomerID  string `json:"customerId"`
		Type        string `json:"type"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.CustomerID == "" || req.Type == "" {
		return respondBadRequest(c, "customerId and type are required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO crm_activities (id, tenant_id, customer_id, type, description, created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		id, tid, req.CustomerID, req.Type, req.Description, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "type": req.Type, "createdAt": now})
}

// ListLoyaltyTiers GET /api/v1/crm-tiers
func (h *Handler) ListLoyaltyTiers(c *fiber.Ctx) error {
	tid := getTenantID(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(min_points,0), COALESCE(multiplier,1), COALESCE(color,''), created_at
		FROM crm_loyalty_tiers WHERE tenant_id=$1 ORDER BY min_points ASC`, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, color string
		var minPts int
		var mult float64
		var createdAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &minPts, &mult, &color, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "name": name, "minPoints": minPts, "multiplier": mult, "color": color, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, items)
}

// ListLoyaltyTransactions GET /api/v1/crm-loyalty
func (h *Handler) ListLoyaltyTransactions(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(customer_id,''), COALESCE(type,''), COALESCE(points,0),
		COALESCE(description,''), COALESCE(reference_id,''), created_at
		FROM crm_loyalty_transactions WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, custID, tp, desc, ref string
		var pts int
		var createdAt time.Time
		if err := rows.Scan(&id, &tenantID, &custID, &tp, &pts, &desc, &ref, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "customerId": custID, "type": tp, "points": pts, "description": desc, "referenceId": ref, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM crm_loyalty_transactions WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}
