package publicapi

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListCars GET /api/v1/cars
func (h *Handler) ListCars(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	status := c.Query("status")
	brand := c.Query("brand")

	q := `SELECT id, tenant_id, COALESCE(brand,''), COALESCE(model,''), COALESCE(year,0), COALESCE(color,''),
		COALESCE(license_plate,''), COALESCE(vin,''), COALESCE(mileage,0), COALESCE(cost_price,0), COALESCE(selling_price,0),
		COALESCE(status,'available'), COALESCE(showroom_id,''), created_at, updated_at
		FROM cars WHERE tenant_id=$1`
	args := []interface{}{tid}
	idx := 2
	if status != "" {
		q += fmt.Sprintf(` AND status=$%d`, idx)
		args = append(args, status)
		idx++
	}
	if brand != "" {
		q += fmt.Sprintf(` AND brand ILIKE $%d`, idx)
		args = append(args, "%"+brand+"%")
		idx++
	}
	q += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, idx, idx+1)
	args = append(args, limit, offset)

	rows, err := h.db.DB.Query(q, args...)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, br, model, color, plate, vin, st, showID string
		var year, mileage int
		var cost, sell float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &br, &model, &year, &color, &plate, &vin, &mileage, &cost, &sell, &st, &showID, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "brand": br, "model": model, "year": year, "color": color,
			"licensePlate": plate, "vin": vin, "mileage": mileage,
			"costPrice": cost, "sellingPrice": sell, "status": st, "showroomId": showID,
			"createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM cars WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetCar GET /api/v1/cars/:id
func (h *Handler) GetCar(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var br, model, color, plate, vin, st, showID string
	var year, mileage int
	var cost, sell float64
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(brand,''), COALESCE(model,''), COALESCE(year,0), COALESCE(color,''),
		COALESCE(license_plate,''), COALESCE(vin,''), COALESCE(mileage,0), COALESCE(cost_price,0), COALESCE(selling_price,0),
		COALESCE(status,'available'), COALESCE(showroom_id,''), created_at, updated_at
		FROM cars WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&br, &model, &year, &color, &plate, &vin, &mileage, &cost, &sell, &st, &showID, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Car not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "brand": br, "model": model, "year": year, "color": color,
		"licensePlate": plate, "vin": vin, "mileage": mileage,
		"costPrice": cost, "sellingPrice": sell, "status": st, "showroomId": showID,
		"createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateCar POST /api/v1/cars
func (h *Handler) CreateCar(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Brand        string  `json:"brand"`
		Model        string  `json:"model"`
		Year         int     `json:"year"`
		Color        string  `json:"color"`
		LicensePlate string  `json:"licensePlate"`
		VIN          string  `json:"vin"`
		Mileage      int     `json:"mileage"`
		CostPrice    float64 `json:"costPrice"`
		SellingPrice float64 `json:"sellingPrice"`
		ShowroomID   string  `json:"showroomId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Brand == "" || req.Model == "" {
		return respondBadRequest(c, "brand and model are required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO cars (id, tenant_id, brand, model, year, color, license_plate, vin, mileage, cost_price, selling_price, status, showroom_id, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'available',$12,$13,$14)`,
		id, tid, req.Brand, req.Model, req.Year, req.Color, req.LicensePlate, req.VIN, req.Mileage, req.CostPrice, req.SellingPrice, req.ShowroomID, now, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "brand": req.Brand, "model": req.Model, "status": "available", "createdAt": now})
}

// UpdateCar PUT /api/v1/cars/:id
func (h *Handler) UpdateCar(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Brand        string  `json:"brand"`
		Model        string  `json:"model"`
		Year         int     `json:"year"`
		Color        string  `json:"color"`
		LicensePlate string  `json:"licensePlate"`
		VIN          string  `json:"vin"`
		Mileage      int     `json:"mileage"`
		CostPrice    float64 `json:"costPrice"`
		SellingPrice float64 `json:"sellingPrice"`
		Status       string  `json:"status"`
		ShowroomID   string  `json:"showroomId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	res, err := h.db.DB.Exec(`UPDATE cars SET brand=$1, model=$2, year=$3, color=$4, license_plate=$5, vin=$6,
		mileage=$7, cost_price=$8, selling_price=$9, status=$10, showroom_id=$11, updated_at=$12
		WHERE id=$13 AND tenant_id=$14`,
		req.Brand, req.Model, req.Year, req.Color, req.LicensePlate, req.VIN, req.Mileage, req.CostPrice, req.SellingPrice, req.Status, req.ShowroomID, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Car not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteCar DELETE /api/v1/cars/:id
func (h *Handler) DeleteCar(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM cars WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}

// ListCarParts GET /api/v1/car-parts
func (h *Handler) ListCarParts(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(sku,''), COALESCE(category,''),
		COALESCE(stock,0), COALESCE(min_stock,0), COALESCE(unit,''), COALESCE(cost_price,0), COALESCE(selling_price,0),
		created_at, updated_at
		FROM car_parts WHERE tenant_id=$1 ORDER BY name ASC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, sku, cat, unit string
		var stock, minStock int
		var cost, sell float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &sku, &cat, &stock, &minStock, &unit, &cost, &sell, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "name": name, "sku": sku, "category": cat, "stock": stock, "minStock": minStock,
			"unit": unit, "costPrice": cost, "sellingPrice": sell, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM car_parts WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// ListCarBookings GET /api/v1/car-bookings
func (h *Handler) ListCarBookings(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(booking_number,''), COALESCE(car_id,''), COALESCE(customer_id,''),
		COALESCE(status,'pending'), COALESCE(booking_date,''), COALESCE(deposit_amount,0), COALESCE(total_amount,0),
		COALESCE(notes,''), created_at, updated_at
		FROM car_bookings WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, num, carID, custID, status, bDate, notes string
		var deposit, total float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &num, &carID, &custID, &status, &bDate, &deposit, &total, &notes, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "bookingNumber": num, "carId": carID, "customerId": custID,
			"status": status, "bookingDate": bDate, "depositAmount": deposit, "totalAmount": total,
			"notes": notes, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM car_bookings WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// ListServiceJobs GET /api/v1/service-jobs
func (h *Handler) ListServiceJobs(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(job_number,''), COALESCE(car_id,''), COALESCE(customer_id,''),
		COALESCE(job_type,''), COALESCE(status,'pending'), COALESCE(description,''),
		COALESCE(estimated_price,0), COALESCE(actual_price,0), created_at, updated_at
		FROM service_jobs WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, jobNum, carID, custID, jobType, status, desc string
		var est, actual float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &jobNum, &carID, &custID, &jobType, &status, &desc, &est, &actual, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "jobNumber": jobNum, "carId": carID, "customerId": custID,
			"jobType": jobType, "status": status, "description": desc,
			"estimatedPrice": est, "actualPrice": actual, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM service_jobs WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetServiceJob GET /api/v1/service-jobs/:id
func (h *Handler) GetServiceJob(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var jobNum, carID, custID, jobType, status, desc string
	var est, actual float64
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(job_number,''), COALESCE(car_id,''), COALESCE(customer_id,''),
		COALESCE(job_type,''), COALESCE(status,'pending'), COALESCE(description,''),
		COALESCE(estimated_price,0), COALESCE(actual_price,0), created_at, updated_at
		FROM service_jobs WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&jobNum, &carID, &custID, &jobType, &status, &desc, &est, &actual, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Service job not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "jobNumber": jobNum, "carId": carID, "customerId": custID,
		"jobType": jobType, "status": status, "description": desc,
		"estimatedPrice": est, "actualPrice": actual, "createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// ListShowrooms GET /api/v1/showrooms
func (h *Handler) ListShowrooms(c *fiber.Ctx) error {
	tid := getTenantID(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(address,''), COALESCE(phone,''), is_active, created_at
		FROM showrooms WHERE tenant_id=$1 ORDER BY name ASC`, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, addr, phone string
		var isActive bool
		var createdAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &addr, &phone, &isActive, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "name": name, "address": addr, "phone": phone, "isActive": isActive, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, items)
}

// ListCarCustomers GET /api/v1/car-customers
func (h *Handler) ListCarCustomers(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(phone,''), COALESCE(email,''),
		COALESCE(id_card,''), COALESCE(address,''), created_at, updated_at
		FROM car_customers WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, phone, email, idCard, addr string
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &phone, &email, &idCard, &addr, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "name": name, "phone": phone, "email": email, "idCard": idCard, "address": addr, "createdAt": createdAt, "updatedAt": updatedAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM car_customers WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}
