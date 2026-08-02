package publicapi

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListInventoryItems GET /api/v1/inventory
func (h *Handler) ListInventoryItems(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(sku,''), COALESCE(category_id,''),
		COALESCE(unit,''), COALESCE(stock_quantity,0), COALESCE(min_stock,0), COALESCE(cost_price,0), COALESCE(selling_price,0),
		is_active, created_at, updated_at
		FROM inventory_items WHERE tenant_id=$1 ORDER BY name ASC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, sku, catID, unit string
		var stock, minStock int
		var cost, sell float64
		var isActive bool
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &sku, &catID, &unit, &stock, &minStock, &cost, &sell, &isActive, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "name": name, "sku": sku, "categoryId": catID, "unit": unit,
			"stockQuantity": stock, "minStock": minStock, "costPrice": cost, "sellingPrice": sell,
			"isActive": isActive, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM inventory_items WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetInventoryItem GET /api/v1/inventory/:id
func (h *Handler) GetInventoryItem(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var name, sku, catID, unit, desc string
	var stock, minStock int
	var cost, sell float64
	var isActive bool
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(name,''), COALESCE(sku,''), COALESCE(category_id,''), COALESCE(unit,''),
		COALESCE(description,''), COALESCE(stock_quantity,0), COALESCE(min_stock,0), COALESCE(cost_price,0), COALESCE(selling_price,0),
		is_active, created_at, updated_at
		FROM inventory_items WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&name, &sku, &catID, &unit, &desc, &stock, &minStock, &cost, &sell, &isActive, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Inventory item not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "name": name, "sku": sku, "categoryId": catID, "unit": unit, "description": desc,
		"stockQuantity": stock, "minStock": minStock, "costPrice": cost, "sellingPrice": sell,
		"isActive": isActive, "createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateInventoryItem POST /api/v1/inventory
func (h *Handler) CreateInventoryItem(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Name         string  `json:"name"`
		SKU          string  `json:"sku"`
		CategoryID   string  `json:"categoryId"`
		Unit         string  `json:"unit"`
		Description  string  `json:"description"`
		Stock        int     `json:"stockQuantity"`
		MinStock     int     `json:"minStock"`
		CostPrice    float64 `json:"costPrice"`
		SellingPrice float64 `json:"sellingPrice"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Name == "" {
		return respondBadRequest(c, "name is required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO inventory_items (id, tenant_id, name, sku, category_id, unit, description, stock_quantity, min_stock, cost_price, selling_price, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,true,$12,$13)`,
		id, tid, req.Name, req.SKU, req.CategoryID, req.Unit, req.Description, req.Stock, req.MinStock, req.CostPrice, req.SellingPrice, now, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "name": req.Name, "createdAt": now})
}

// UpdateInventoryItem PUT /api/v1/inventory/:id
func (h *Handler) UpdateInventoryItem(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Name         string  `json:"name"`
		SKU          string  `json:"sku"`
		CategoryID   string  `json:"categoryId"`
		Unit         string  `json:"unit"`
		Description  string  `json:"description"`
		Stock        int     `json:"stockQuantity"`
		MinStock     int     `json:"minStock"`
		CostPrice    float64 `json:"costPrice"`
		SellingPrice float64 `json:"sellingPrice"`
		IsActive     *bool   `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	res, err := h.db.DB.Exec(`UPDATE inventory_items SET name=$1, sku=$2, category_id=$3, unit=$4, description=$5,
		stock_quantity=$6, min_stock=$7, cost_price=$8, selling_price=$9, is_active=$10, updated_at=$11
		WHERE id=$12 AND tenant_id=$13`,
		req.Name, req.SKU, req.CategoryID, req.Unit, req.Description, req.Stock, req.MinStock, req.CostPrice, req.SellingPrice, isActive, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Inventory item not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteInventoryItem DELETE /api/v1/inventory/:id
func (h *Handler) DeleteInventoryItem(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM inventory_items WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}

// ListStockMovements GET /api/v1/stock-movements
func (h *Handler) ListStockMovements(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(item_id,''), COALESCE(type,''), COALESCE(quantity,0),
		COALESCE(reference_number,''), COALESCE(notes,''), created_at
		FROM stock_movements WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, itemID, tp, ref, notes string
		var qty int
		var createdAt time.Time
		if err := rows.Scan(&id, &tenantID, &itemID, &tp, &qty, &ref, &notes, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "itemId": itemID, "type": tp, "quantity": qty, "referenceNumber": ref, "notes": notes, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM stock_movements WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// CreateStockMovement POST /api/v1/stock-movements
func (h *Handler) CreateStockMovement(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		ItemID          string `json:"itemId"`
		Type            string `json:"type"`
		Quantity        int    `json:"quantity"`
		ReferenceNumber string `json:"referenceNumber"`
		Notes           string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.ItemID == "" || req.Type == "" || req.Quantity == 0 {
		return respondBadRequest(c, "itemId, type, and quantity are required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO stock_movements (id, tenant_id, item_id, type, quantity, reference_number, notes, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, id, tid, req.ItemID, req.Type, req.Quantity, req.ReferenceNumber, req.Notes, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "type": req.Type, "quantity": req.Quantity, "createdAt": now})
}
