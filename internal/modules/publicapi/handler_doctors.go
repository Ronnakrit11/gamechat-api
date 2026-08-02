package publicapi

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListDoctors GET /api/v1/doctors
func (h *Handler) ListDoctors(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)

	rows, err := h.db.DB.Query(`
		SELECT id, tenant_id, name, COALESCE(license_number,''), COALESCE(specialty,''), COALESCE(phone,''), COALESCE(email,''), COALESCE(avatar_url,''), is_active, created_at, updated_at
		FROM doctors WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()

	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, license, specialty, phone, email, avatar string
		var isActive bool
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &license, &specialty, &phone, &email, &avatar, &isActive, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "tenantId": tenantID, "name": name, "licenseNumber": license,
			"specialty": specialty, "phone": phone, "email": email, "avatarUrl": avatar,
			"isActive": isActive, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM doctors WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetDoctor GET /api/v1/doctors/:id
func (h *Handler) GetDoctor(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var name, license, specialty, phone, email, avatar string
	var isActive bool
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`
		SELECT name, COALESCE(license_number,''), COALESCE(specialty,''), COALESCE(phone,''), COALESCE(email,''), COALESCE(avatar_url,''), is_active, created_at, updated_at
		FROM doctors WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(&name, &license, &specialty, &phone, &email, &avatar, &isActive, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Doctor not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "name": name, "licenseNumber": license, "specialty": specialty,
		"phone": phone, "email": email, "avatarUrl": avatar, "isActive": isActive,
		"createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateDoctor POST /api/v1/doctors
func (h *Handler) CreateDoctor(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		Name          string `json:"name"`
		LicenseNumber string `json:"licenseNumber"`
		Specialty     string `json:"specialty"`
		Phone         string `json:"phone"`
		Email         string `json:"email"`
		AvatarURL     string `json:"avatarUrl"`
		IsActive      *bool  `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.Name == "" {
		return respondBadRequest(c, "name is required")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO doctors (id, tenant_id, name, license_number, specialty, phone, email, avatar_url, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, id, tid, req.Name, req.LicenseNumber, req.Specialty, req.Phone, req.Email, req.AvatarURL, isActive, now, now)
	if err != nil {
		return respondServerError(c, "Failed to create doctor: "+err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "name": req.Name, "createdAt": now})
}

// UpdateDoctor PUT /api/v1/doctors/:id
func (h *Handler) UpdateDoctor(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		Name          string `json:"name"`
		LicenseNumber string `json:"licenseNumber"`
		Specialty     string `json:"specialty"`
		Phone         string `json:"phone"`
		Email         string `json:"email"`
		AvatarURL     string `json:"avatarUrl"`
		IsActive      *bool  `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	res, err := h.db.DB.Exec(`UPDATE doctors SET name=$1, license_number=$2, specialty=$3, phone=$4, email=$5, avatar_url=$6, is_active=$7, updated_at=$8 WHERE id=$9 AND tenant_id=$10`,
		req.Name, req.LicenseNumber, req.Specialty, req.Phone, req.Email, req.AvatarURL, isActive, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Doctor not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteDoctor DELETE /api/v1/doctors/:id
func (h *Handler) DeleteDoctor(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM doctors WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}
