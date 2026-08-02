package publicapi

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// ListCourseBundles GET /api/v1/course-bundles
func (h *Handler) ListCourseBundles(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(name,''), COALESCE(description,''),
		COALESCE(original_price,0), COALESCE(selling_price,0), COALESCE(validity_days,0), is_active, created_at, updated_at
		FROM course_bundles WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, name, desc string
		var origPrice, sellPrice float64
		var validity int
		var isActive bool
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &name, &desc, &origPrice, &sellPrice, &validity, &isActive, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "name": name, "description": desc,
			"originalPrice": origPrice, "sellingPrice": sellPrice, "validityDays": validity,
			"isActive": isActive, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM course_bundles WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetCourseBundle GET /api/v1/course-bundles/:id
func (h *Handler) GetCourseBundle(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var name, desc string
	var origPrice, sellPrice float64
	var validity int
	var isActive bool
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(name,''), COALESCE(description,''),
		COALESCE(original_price,0), COALESCE(selling_price,0), COALESCE(validity_days,0), is_active, created_at, updated_at
		FROM course_bundles WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&name, &desc, &origPrice, &sellPrice, &validity, &isActive, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Course bundle not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "name": name, "description": desc,
		"originalPrice": origPrice, "sellingPrice": sellPrice, "validityDays": validity,
		"isActive": isActive, "createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// ListCoursePurchases GET /api/v1/course-purchases
func (h *Handler) ListCoursePurchases(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT id, tenant_id, COALESCE(bundle_id,''), COALESCE(patient_id,''),
		COALESCE(status,'active'), COALESCE(total_sessions,0), COALESCE(used_sessions,0), COALESCE(remaining_sessions,0),
		COALESCE(amount_paid,0), created_at, updated_at
		FROM course_purchases WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, bundleID, patientID, status string
		var totalSess, usedSess, remainSess int
		var paid float64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &bundleID, &patientID, &status, &totalSess, &usedSess, &remainSess, &paid, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "bundleId": bundleID, "patientId": patientID, "status": status,
			"totalSessions": totalSess, "usedSessions": usedSess, "remainingSessions": remainSess,
			"amountPaid": paid, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM course_purchases WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetCoursePurchase GET /api/v1/course-purchases/:id
func (h *Handler) GetCoursePurchase(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var bundleID, patientID, status string
	var totalSess, usedSess, remainSess int
	var paid float64
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(bundle_id,''), COALESCE(patient_id,''), COALESCE(status,'active'),
		COALESCE(total_sessions,0), COALESCE(used_sessions,0), COALESCE(remaining_sessions,0), COALESCE(amount_paid,0),
		created_at, updated_at
		FROM course_purchases WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&bundleID, &patientID, &status, &totalSess, &usedSess, &remainSess, &paid, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Course purchase not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "bundleId": bundleID, "patientId": patientID, "status": status,
		"totalSessions": totalSess, "usedSessions": usedSess, "remainingSessions": remainSess,
		"amountPaid": paid, "createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// ListCourseUsageLogs GET /api/v1/course-usage-logs
func (h *Handler) ListCourseUsageLogs(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	rows, err := h.db.DB.Query(`SELECT l.id, l.purchase_id, COALESCE(l.doctor_id,''), COALESCE(l.service_name,''),
		COALESCE(l.doctor_fee,0), l.created_at
		FROM course_usage_logs l
		JOIN course_purchases p ON p.id = l.purchase_id
		WHERE p.tenant_id=$1 ORDER BY l.created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var id, purchaseID, doctorID, serviceName string
		var fee float64
		var createdAt time.Time
		if err := rows.Scan(&id, &purchaseID, &doctorID, &serviceName, &fee, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{"id": id, "purchaseId": purchaseID, "doctorId": doctorID, "serviceName": serviceName, "doctorFee": fee, "createdAt": createdAt})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, items)
}

// GetDoctorFeeSummary GET /api/v1/doctor-fees/summary
func (h *Handler) GetDoctorFeeSummary(c *fiber.Ctx) error {
	tid := getTenantID(c)
	from := c.Query("from")
	to := c.Query("to")
	if from == "" {
		from = time.Now().Format("2006-01") + "-01"
	}
	if to == "" {
		to = time.Now().Format("2006-01-02")
	}

	rows, err := h.db.DB.Query(`SELECT COALESCE(l.doctor_id,''), COALESCE(d.name,'Unknown'), COUNT(*), COALESCE(SUM(l.doctor_fee),0)
		FROM course_usage_logs l
		JOIN course_purchases p ON p.id = l.purchase_id
		LEFT JOIN doctors d ON d.id = l.doctor_id
		WHERE p.tenant_id=$1 AND l.created_at >= $2 AND l.created_at <= $3::date + interval '1 day'
		GROUP BY l.doctor_id, d.name ORDER BY SUM(l.doctor_fee) DESC`, tid, from, to)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()
	var items []fiber.Map
	for rows.Next() {
		var doctorID, doctorName string
		var count int
		var totalFee float64
		if err := rows.Scan(&doctorID, &doctorName, &count, &totalFee); err != nil {
			continue
		}
		items = append(items, fiber.Map{"doctorId": doctorID, "doctorName": doctorName, "sessionCount": count, "totalFee": totalFee})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, fiber.Map{"from": from, "to": to, "summary": items})
}
