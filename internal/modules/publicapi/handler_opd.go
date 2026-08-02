package publicapi

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListOPDVisits GET /api/v1/opd-visits
func (h *Handler) ListOPDVisits(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	date := c.Query("date")
	status := c.Query("status")

	q := `SELECT id, tenant_id, COALESCE(patient_id,''), COALESCE(doctor_id,''), COALESCE(visit_number,''),
		COALESCE(visit_date,''), COALESCE(visit_type,''), COALESCE(status,'in_progress'),
		COALESCE(chief_complaint,''), COALESCE(diagnosis,''), COALESCE(icd10_code,''),
		created_at, updated_at
		FROM opd_visits WHERE tenant_id=$1`
	args := []interface{}{tid}
	idx := 2
	if date != "" {
		q += fmt.Sprintf(` AND visit_date=$%d`, idx)
		args = append(args, date)
		idx++
	}
	if status != "" {
		q += fmt.Sprintf(` AND status=$%d`, idx)
		args = append(args, status)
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
		var id, tenantID, patientID, doctorID, visitNum, visitDate, visitType, st, complaint, diag, icd string
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &patientID, &doctorID, &visitNum, &visitDate, &visitType, &st, &complaint, &diag, &icd, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "patientId": patientID, "doctorId": doctorID, "visitNumber": visitNum,
			"visitDate": visitDate, "visitType": visitType, "status": st,
			"chiefComplaint": complaint, "diagnosis": diag, "icd10Code": icd,
			"createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM opd_visits WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetOPDVisit GET /api/v1/opd-visits/:id
func (h *Handler) GetOPDVisit(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")

	var patientID, doctorID, visitNum, visitDate, visitType, st, complaint, diag, icd, plan, notes string
	var bp, hr, temp, rr, spo2, weight, height, bmi sql.NullString
	var createdAt, updatedAt time.Time

	err := h.db.DB.QueryRow(`SELECT COALESCE(patient_id,''), COALESCE(doctor_id,''), COALESCE(visit_number,''),
		COALESCE(visit_date,''), COALESCE(visit_type,''), COALESCE(status,'in_progress'),
		COALESCE(chief_complaint,''), COALESCE(diagnosis,''), COALESCE(icd10_code,''),
		COALESCE(treatment_plan,''), COALESCE(notes,''),
		blood_pressure, heart_rate, temperature, respiratory_rate, spo2, weight, height, bmi,
		created_at, updated_at
		FROM opd_visits WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&patientID, &doctorID, &visitNum, &visitDate, &visitType, &st,
		&complaint, &diag, &icd, &plan, &notes,
		&bp, &hr, &temp, &rr, &spo2, &weight, &height, &bmi,
		&createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "OPD Visit not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "patientId": patientID, "doctorId": doctorID, "visitNumber": visitNum,
		"visitDate": visitDate, "visitType": visitType, "status": st,
		"chiefComplaint": complaint, "diagnosis": diag, "icd10Code": icd,
		"treatmentPlan": plan, "notes": notes,
		"vitals": fiber.Map{
			"bloodPressure": ns(bp), "heartRate": ns(hr), "temperature": ns(temp),
			"respiratoryRate": ns(rr), "spo2": ns(spo2), "weight": ns(weight),
			"height": ns(height), "bmi": ns(bmi),
		},
		"createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateOPDVisit POST /api/v1/opd-visits
func (h *Handler) CreateOPDVisit(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		PatientID      string `json:"patientId"`
		DoctorID       string `json:"doctorId"`
		VisitDate      string `json:"visitDate"`
		VisitType      string `json:"visitType"`
		ChiefComplaint string `json:"chiefComplaint"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.PatientID == "" {
		return respondBadRequest(c, "patientId is required")
	}
	if req.VisitDate == "" {
		req.VisitDate = time.Now().Format("2006-01-02")
	}
	if req.VisitType == "" {
		req.VisitType = "new"
	}

	// Generate visit number
	var count int
	h.db.DB.QueryRow(`SELECT COUNT(*)+1 FROM opd_visits WHERE tenant_id=$1 AND visit_date=$2`, tid, req.VisitDate).Scan(&count)
	visitNum := fmt.Sprintf("OPD-%s-%03d", time.Now().Format("20060102"), count)

	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO opd_visits (id, tenant_id, patient_id, doctor_id, visit_number, visit_date, visit_type, status, chief_complaint, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,'in_progress',$8,$9,$10)`,
		id, tid, req.PatientID, req.DoctorID, visitNum, req.VisitDate, req.VisitType, req.ChiefComplaint, now, now)
	if err != nil {
		return respondServerError(c, "Failed to create OPD visit: "+err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "visitNumber": visitNum, "status": "in_progress", "createdAt": now})
}

// UpdateOPDVisit PUT /api/v1/opd-visits/:id
func (h *Handler) UpdateOPDVisit(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		DoctorID       string `json:"doctorId"`
		Status         string `json:"status"`
		ChiefComplaint string `json:"chiefComplaint"`
		Diagnosis      string `json:"diagnosis"`
		ICD10Code      string `json:"icd10Code"`
		TreatmentPlan  string `json:"treatmentPlan"`
		Notes          string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	res, err := h.db.DB.Exec(`UPDATE opd_visits SET doctor_id=$1, status=$2, chief_complaint=$3, diagnosis=$4,
		icd10_code=$5, treatment_plan=$6, notes=$7, updated_at=$8 WHERE id=$9 AND tenant_id=$10`,
		req.DoctorID, req.Status, req.ChiefComplaint, req.Diagnosis, req.ICD10Code, req.TreatmentPlan, req.Notes, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "OPD Visit not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteOPDVisit DELETE /api/v1/opd-visits/:id
func (h *Handler) DeleteOPDVisit(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM opd_visits WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}

// ListLabResults GET /api/v1/opd-visits/:id/labs
func (h *Handler) ListLabResults(c *fiber.Ctx) error {
	tid := getTenantID(c)
	visitID := c.Params("id")

	rows, err := h.db.DB.Query(`SELECT l.id, l.visit_id, COALESCE(l.test_type,''), COALESCE(l.test_name,''),
		COALESCE(l.result,''), COALESCE(l.unit,''), COALESCE(l.reference_range,''), COALESCE(l.status,'pending'),
		COALESCE(l.notes,''), l.created_at
		FROM opd_lab_results l
		JOIN opd_visits v ON v.id = l.visit_id
		WHERE l.visit_id=$1 AND v.tenant_id=$2 ORDER BY l.created_at DESC`, visitID, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()

	var items []fiber.Map
	for rows.Next() {
		var id, vid, testType, testName, result, unit, refRange, status, notes string
		var createdAt time.Time
		if err := rows.Scan(&id, &vid, &testType, &testName, &result, &unit, &refRange, &status, &notes, &createdAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "visitId": vid, "testType": testType, "testName": testName,
			"result": result, "unit": unit, "referenceRange": refRange, "status": status,
			"notes": notes, "createdAt": createdAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}
	return respondOK(c, items)
}

// CreateLabResult POST /api/v1/opd-visits/:id/labs
func (h *Handler) CreateLabResult(c *fiber.Ctx) error {
	visitID := c.Params("id")
	var req struct {
		TestType       string `json:"testType"`
		TestName       string `json:"testName"`
		Result         string `json:"result"`
		Unit           string `json:"unit"`
		ReferenceRange string `json:"referenceRange"`
		Status         string `json:"status"`
		Notes          string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.TestName == "" {
		return respondBadRequest(c, "testName is required")
	}
	if req.Status == "" {
		req.Status = "pending"
	}
	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO opd_lab_results (id, visit_id, test_type, test_name, result, unit, reference_range, status, notes, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		id, visitID, req.TestType, req.TestName, req.Result, req.Unit, req.ReferenceRange, req.Status, req.Notes, now, now)
	if err != nil {
		return respondServerError(c, "Failed to create lab result: "+err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "testName": req.TestName, "createdAt": now})
}

// ns extracts string from sql.NullString
func ns(n sql.NullString) string {
	if n.Valid {
		return n.String
	}
	return ""
}
