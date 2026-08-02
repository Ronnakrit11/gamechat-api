package publicapi

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListMedications GET /api/v1/medications
func (h *Handler) ListMedications(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)

	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(generic_name,''),
		COALESCE(category,''), COALESCE(dosage_form,''), COALESCE(strength,''), COALESCE(unit,''),
		COALESCE(stock_quantity,0), COALESCE(min_stock,0), COALESCE(price,0),
		created_at, updated_at
		FROM medications WHERE tenant_id=$1 ORDER BY name ASC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()

	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, generic, cat, form, strength, unit string
		var stock, minStock int
		var price float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &generic, &cat, &form, &strength, &unit, &stock, &minStock, &price, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "name": name, "genericName": generic, "category": cat,
			"dosageForm": form, "strength": strength, "unit": unit,
			"stockQuantity": stock, "minStock": minStock, "price": price,
			"createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM medications WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetMedication GET /api/v1/medications/:id
func (h *Handler) GetMedication(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var name, generic, cat, form, strength, unit string
	var stock, minStock int
	var price float64
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(name,''), COALESCE(generic_name,''), COALESCE(category,''),
		COALESCE(dosage_form,''), COALESCE(strength,''), COALESCE(unit,''),
		COALESCE(stock_quantity,0), COALESCE(min_stock,0), COALESCE(price,0), created_at, updated_at
		FROM medications WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&name, &generic, &cat, &form, &strength, &unit, &stock, &minStock, &price, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Medication not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "name": name, "genericName": generic, "category": cat,
		"dosageForm": form, "strength": strength, "unit": unit,
		"stockQuantity": stock, "minStock": minStock, "price": price,
		"createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateMedication POST /api/v1/medications
func (h *Handler) CreateMedication(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Name        string  `json:"name"`
		GenericName string  `json:"genericName"`
		Category    string  `json:"category"`
		DosageForm  string  `json:"dosageForm"`
		Strength    string  `json:"strength"`
		Unit        string  `json:"unit"`
		Stock       int     `json:"stockQuantity"`
		MinStock    int     `json:"minStock"`
		Price       float64 `json:"price"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Name == "" {
		return respondBadRequest(c, "name is required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO medications (id, tenant_id, name, generic_name, category, dosage_form, strength, unit, stock_quantity, min_stock, price, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		id, tid, req.Name, req.GenericName, req.Category, req.DosageForm, req.Strength, req.Unit, req.Stock, req.MinStock, req.Price, now, now)
	if err != nil {
		return respondServerError(c, "Failed to create medication: "+err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "name": req.Name, "createdAt": now})
}

// UpdateMedication PUT /api/v1/medications/:id
func (h *Handler) UpdateMedication(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Name        string  `json:"name"`
		GenericName string  `json:"genericName"`
		Category    string  `json:"category"`
		DosageForm  string  `json:"dosageForm"`
		Strength    string  `json:"strength"`
		Unit        string  `json:"unit"`
		Stock       int     `json:"stockQuantity"`
		MinStock    int     `json:"minStock"`
		Price       float64 `json:"price"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	res, err := h.db.DB.Exec(`UPDATE medications SET name=$1, generic_name=$2, category=$3, dosage_form=$4,
		strength=$5, unit=$6, stock_quantity=$7, min_stock=$8, price=$9, updated_at=$10
		WHERE id=$11 AND tenant_id=$12`,
		req.Name, req.GenericName, req.Category, req.DosageForm, req.Strength, req.Unit, req.Stock, req.MinStock, req.Price, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Medication not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteMedication DELETE /api/v1/medications/:id
func (h *Handler) DeleteMedication(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM medications WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}
