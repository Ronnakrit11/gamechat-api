package publicapi

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListTreatments GET /api/v1/treatments
func (h *Handler) ListTreatments(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	patientID := c.Query("patientId")

	q := `SELECT id, tenant_id, COALESCE(patient_id,''), COALESCE(doctor_id,''),
		COALESCE(service_id,''), COALESCE(notes,''), COALESCE(status,''),
		COALESCE(total_price,0), created_at, updated_at
		FROM treatment_records WHERE tenant_id=$1`
	args := []interface{}{tid}
	idx := 2
	if patientID != "" {
		q += ` AND patient_id=$2`
		args = append(args, patientID)
		idx = 3
	}
	q += ` ORDER BY created_at DESC LIMIT $` + fmtInt(idx) + ` OFFSET $` + fmtInt(idx+1)
	args = append(args, limit, offset)

	rows, err := h.db.DB.Query(q, args...)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()

	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, pid, did, sid, notes, status string
		var total float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &pid, &did, &sid, &notes, &status, &total, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "patientId": pid, "doctorId": did, "serviceId": sid,
			"notes": notes, "status": status, "totalPrice": total,
			"createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM treatment_records WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetTreatment GET /api/v1/treatments/:id
func (h *Handler) GetTreatment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")

	var pid, did, sid, notes, status string
	var total float64
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(patient_id,''), COALESCE(doctor_id,''), COALESCE(service_id,''),
		COALESCE(notes,''), COALESCE(status,''), COALESCE(total_price,0), created_at, updated_at
		FROM treatment_records WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&pid, &did, &sid, &notes, &status, &total, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Treatment not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "patientId": pid, "doctorId": did, "serviceId": sid,
		"notes": notes, "status": status, "totalPrice": total,
		"createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateTreatment POST /api/v1/treatments
func (h *Handler) CreateTreatment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		PatientID  string  `json:"patientId"`
		DoctorID   string  `json:"doctorId"`
		ServiceID  string  `json:"serviceId"`
		Notes      string  `json:"notes"`
		TotalPrice float64 `json:"totalPrice"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.PatientID == "" {
		return respondBadRequest(c, "patientId is required")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO treatment_records (id, tenant_id, patient_id, doctor_id, service_id, notes, status, total_price, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,'pending',$7,$8,$9)`,
		id, tid, req.PatientID, req.DoctorID, req.ServiceID, req.Notes, req.TotalPrice, now, now)
	if err != nil {
		return respondServerError(c, "Failed to create treatment: "+err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "status": "pending", "createdAt": now})
}

// UpdateTreatment PUT /api/v1/treatments/:id
func (h *Handler) UpdateTreatment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		DoctorID   string  `json:"doctorId"`
		ServiceID  string  `json:"serviceId"`
		Notes      string  `json:"notes"`
		Status     string  `json:"status"`
		TotalPrice float64 `json:"totalPrice"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	res, err := h.db.DB.Exec(`UPDATE treatment_records SET doctor_id=$1, service_id=$2, notes=$3, status=$4, total_price=$5, updated_at=$6
		WHERE id=$7 AND tenant_id=$8`, req.DoctorID, req.ServiceID, req.Notes, req.Status, req.TotalPrice, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Treatment not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteTreatment DELETE /api/v1/treatments/:id
func (h *Handler) DeleteTreatment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM treatment_records WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}

func fmtInt(n int) string {
	return fmt.Sprintf("%d", n)
}
