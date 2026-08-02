package publicapi

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListAppointments GET /api/v1/appointments
func (h *Handler) ListAppointments(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)
	date := c.Query("date")
	status := c.Query("status")

	q := `SELECT id, tenant_id, COALESCE(patient_id,''), COALESCE(doctor_id,''), COALESCE(clinic_id,''),
		appointment_date, appointment_time, COALESCE(duration_minutes,30), COALESCE(status,'scheduled'),
		COALESCE(notes,''), COALESCE(service_type,''), created_at, updated_at
		FROM appointments WHERE tenant_id=$1`
	args := []interface{}{tid}
	idx := 2
	if date != "" {
		q += fmt.Sprintf(` AND appointment_date=$%d`, idx)
		args = append(args, date)
		idx++
	}
	if status != "" {
		q += fmt.Sprintf(` AND status=$%d`, idx)
		args = append(args, status)
		idx++
	}
	q += fmt.Sprintf(` ORDER BY appointment_date DESC, appointment_time DESC LIMIT $%d OFFSET $%d`, idx, idx+1)
	args = append(args, limit, offset)

	rows, err := h.db.DB.Query(q, args...)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()

	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, patientID, doctorID, clinicID, apptDate, apptTime, status, notes, serviceType string
		var duration int
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &patientID, &doctorID, &clinicID, &apptDate, &apptTime, &duration, &status, &notes, &serviceType, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "patientId": patientID, "doctorId": doctorID, "clinicId": clinicID,
			"appointmentDate": apptDate, "appointmentTime": apptTime, "durationMinutes": duration,
			"status": status, "notes": notes, "serviceType": serviceType, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}

	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM appointments WHERE tenant_id=$1`, tid).Scan(&total)
	return respondList(c, items, total, limit, offset)
}

// GetAppointment GET /api/v1/appointments/:id
func (h *Handler) GetAppointment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var patientID, doctorID, clinicID, apptDate, apptTime, status, notes, serviceType string
	var duration int
	var createdAt, updatedAt time.Time
	err := h.db.DB.QueryRow(`SELECT COALESCE(patient_id,''), COALESCE(doctor_id,''), COALESCE(clinic_id,''),
		appointment_date, appointment_time, COALESCE(duration_minutes,30), COALESCE(status,'scheduled'),
		COALESCE(notes,''), COALESCE(service_type,''), created_at, updated_at
		FROM appointments WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&patientID, &doctorID, &clinicID, &apptDate, &apptTime, &duration, &status, &notes, &serviceType, &createdAt, &updatedAt)
	if err != nil {
		return respondNotFound(c, "Appointment not found")
	}
	return respondOK(c, fiber.Map{
		"id": id, "patientId": patientID, "doctorId": doctorID, "clinicId": clinicID,
		"appointmentDate": apptDate, "appointmentTime": apptTime, "durationMinutes": duration,
		"status": status, "notes": notes, "serviceType": serviceType, "createdAt": createdAt, "updatedAt": updatedAt,
	})
}

// CreateAppointment POST /api/v1/appointments
func (h *Handler) CreateAppointment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		PatientID       string `json:"patientId"`
		DoctorID        string `json:"doctorId"`
		ClinicID        string `json:"clinicId"`
		AppointmentDate string `json:"appointmentDate"`
		AppointmentTime string `json:"appointmentTime"`
		DurationMinutes int    `json:"durationMinutes"`
		Notes           string `json:"notes"`
		ServiceType     string `json:"serviceType"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.PatientID == "" || req.AppointmentDate == "" {
		return respondBadRequest(c, "patientId and appointmentDate are required")
	}
	if req.DurationMinutes == 0 {
		req.DurationMinutes = 30
	}

	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`INSERT INTO appointments (id, tenant_id, patient_id, doctor_id, clinic_id, appointment_date, appointment_time, duration_minutes, status, notes, service_type, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'scheduled',$9,$10,$11,$12)`,
		id, tid, req.PatientID, req.DoctorID, req.ClinicID, req.AppointmentDate, req.AppointmentTime, req.DurationMinutes, req.Notes, req.ServiceType, now, now)
	if err != nil {
		return respondServerError(c, "Failed to create appointment: "+err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "appointmentDate": req.AppointmentDate, "status": "scheduled", "createdAt": now})
}

// UpdateAppointment PUT /api/v1/appointments/:id
func (h *Handler) UpdateAppointment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		PatientID       string `json:"patientId"`
		DoctorID        string `json:"doctorId"`
		ClinicID        string `json:"clinicId"`
		AppointmentDate string `json:"appointmentDate"`
		AppointmentTime string `json:"appointmentTime"`
		DurationMinutes int    `json:"durationMinutes"`
		Status          string `json:"status"`
		Notes           string `json:"notes"`
		ServiceType     string `json:"serviceType"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	res, err := h.db.DB.Exec(`UPDATE appointments SET patient_id=$1, doctor_id=$2, clinic_id=$3, appointment_date=$4, appointment_time=$5,
		duration_minutes=$6, status=$7, notes=$8, service_type=$9, updated_at=$10 WHERE id=$11 AND tenant_id=$12`,
		req.PatientID, req.DoctorID, req.ClinicID, req.AppointmentDate, req.AppointmentTime, req.DurationMinutes, req.Status, req.Notes, req.ServiceType, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Appointment not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeleteAppointment DELETE /api/v1/appointments/:id
func (h *Handler) DeleteAppointment(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM appointments WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}
