package publicapi

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListClinics GET /api/v1/clinics
func (h *Handler) ListClinics(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(address,''), COALESCE(phone,''), COALESCE(email,''), is_active, created_at, updated_at
		FROM clinics WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, addr, phone, email string
		var isActive bool
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &addr, &phone, &email, &isActive, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "name": name, "address": addr, "phone": phone, "email": email, "isActive": isActive, "createdAt": createdAt, "updatedAt": updatedAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM clinics WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetClinic GET /api/v1/clinics/:id
func (h *Handler) GetClinic(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var name, addr, phone, email string
	var isActive bool
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(name,''), COALESCE(address,''), COALESCE(phone,''), COALESCE(email,''), is_active, created_at, updated_at
		FROM clinics WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(&name, &addr, &phone, &email, &isActive, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Clinic not found")
	}
	return respondOK(c, fiber.Map{"id": id, "name": name, "address": addr, "phone": phone, "email": email, "isActive": isActive, "createdAt": createdAt, "updatedAt": updatedAt})
}

// CreateClinic POST /api/v1/clinics
func (h *Handler) CreateClinic(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Name    string `json:"name"`
		Address string `json:"address"`
		Phone   string `json:"phone"`
		Email   string `json:"email"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Name == "" {
		return respondBadRequest(c, "name is required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO clinics (id, tenant_id, name, address, phone, email, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,true,$7,$8)`,
		id, tid, req.Name, req.Address, req.Phone, req.Email, now, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "name": req.Name, "createdAt": now})
}

// UpdateClinic PUT /api/v1/clinics/:id
func (h *Handler) UpdateClinic(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Name     string `json:"name"`
		Address  string `json:"address"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		IsActive *bool  `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	res, err := h.db.DB.Exec(`UPDATE clinics SET name=$1, address=$2, phone=$3, email=$4, is_active=$5, updated_at=$6 WHERE id=$7 AND tenant_id=$8`,
		req.Name, req.Address, req.Phone, req.Email, isActive, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Clinic not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteClinic DELETE /api/v1/clinics/:id
func (h *Handler) DeleteClinic(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM clinics WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}

// ListClinicServices GET /api/v1/clinic-services
func (h *Handler) ListClinicServices(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(description,''), COALESCE(price,0), COALESCE(duration_minutes,0),
		COALESCE(category,''), is_active, COALESCE(doctor_fee,0), COALESCE(doctor_fee_type,''), created_at, updated_at
		FROM clinic_services WHERE tenant_id=$1 ORDER BY name ASC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, desc, cat, feeType string
		var price, fee float64
		var dur int
		var isActive bool
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &desc, &price, &dur, &cat, &isActive, &fee, &feeType, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "name": name, "description": desc, "price": price, "durationMinutes": dur, "category": cat, "isActive": isActive, "doctorFee": fee, "doctorFeeType": feeType, "createdAt": createdAt, "updatedAt": updatedAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM clinic_services WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetClinicService GET /api/v1/clinic-services/:id
func (h *Handler) GetClinicService(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var name, desc, cat, feeType string
	var price, fee float64
	var dur int
	var isActive bool
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(name,''), COALESCE(description,''), COALESCE(price,0), COALESCE(duration_minutes,0),
		COALESCE(category,''), is_active, COALESCE(doctor_fee,0), COALESCE(doctor_fee_type,''), created_at, updated_at
		FROM clinic_services WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(&name, &desc, &price, &dur, &cat, &isActive, &fee, &feeType, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Clinic service not found")
	}
	return respondOK(c, fiber.Map{"id": id, "name": name, "description": desc, "price": price, "durationMinutes": dur, "category": cat, "isActive": isActive, "doctorFee": fee, "doctorFeeType": feeType, "createdAt": createdAt, "updatedAt": updatedAt})
}

// CreateClinicService POST /api/v1/clinic-services
func (h *Handler) CreateClinicService(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Name     string  `json:"name"`
		Desc     string  `json:"description"`
		Price    float64 `json:"price"`
		Duration int     `json:"durationMinutes"`
		Category string  `json:"category"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Name == "" {
		return respondBadRequest(c, "name is required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO clinic_services (id, tenant_id, name, description, price, duration_minutes, category, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,true,$8,$9)`,
		id, tid, req.Name, req.Desc, req.Price, req.Duration, req.Category, now, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "name": req.Name, "createdAt": now})
}

// UpdateClinicService PUT /api/v1/clinic-services/:id
func (h *Handler) UpdateClinicService(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Name     string  `json:"name"`
		Desc     string  `json:"description"`
		Price    float64 `json:"price"`
		Duration int     `json:"durationMinutes"`
		Category string  `json:"category"`
		IsActive *bool   `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	res, err := h.db.DB.Exec(`UPDATE clinic_services SET name=$1, description=$2, price=$3, duration_minutes=$4, category=$5, is_active=$6, updated_at=$7 WHERE id=$8 AND tenant_id=$9`,
		req.Name, req.Desc, req.Price, req.Duration, req.Category, isActive, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Clinic service not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteClinicService DELETE /api/v1/clinic-services/:id
func (h *Handler) DeleteClinicService(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM clinic_services WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}

// ListExaminationRooms GET /api/v1/examination-rooms
func (h *Handler) ListExaminationRooms(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(room_number,''), COALESCE(floor,''), COALESCE(status,'available'), is_active, created_at, updated_at
		FROM examination_rooms WHERE tenant_id=$1 ORDER BY name ASC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, roomNum, floor, status string
		var isActive bool
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &roomNum, &floor, &status, &isActive, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "name": name, "roomNumber": roomNum, "floor": floor, "status": status, "isActive": isActive, "createdAt": createdAt, "updatedAt": updatedAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM examination_rooms WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// CreateExaminationRoom POST /api/v1/examination-rooms
func (h *Handler) CreateExaminationRoom(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Name       string `json:"name"`
		RoomNumber string `json:"roomNumber"`
		Floor      string `json:"floor"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Name == "" {
		return respondBadRequest(c, "name is required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO examination_rooms (id, tenant_id, name, room_number, floor, status, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,'available',true,$6,$7)`,
		id, tid, req.Name, req.RoomNumber, req.Floor, now, now)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "name": req.Name, "createdAt": now})
}

// UpdateExaminationRoom PUT /api/v1/examination-rooms/:id
func (h *Handler) UpdateExaminationRoom(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Name       string `json:"name"`
		RoomNumber string `json:"roomNumber"`
		Floor      string `json:"floor"`
		Status     string `json:"status"`
		IsActive   *bool  `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	res, err := h.db.DB.Exec(`UPDATE examination_rooms SET name=$1, room_number=$2, floor=$3, status=$4, is_active=$5, updated_at=$6 WHERE id=$7 AND tenant_id=$8`,
		req.Name, req.RoomNumber, req.Floor, req.Status, isActive, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Examination room not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteExaminationRoom DELETE /api/v1/examination-rooms/:id
func (h *Handler) DeleteExaminationRoom(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM examination_rooms WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}
