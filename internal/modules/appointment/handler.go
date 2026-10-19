package appointment

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service      *Service
	statsService *StatsService
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func NewHandlerWithStats(service *Service, statsService *StatsService) *Handler {
	return &Handler{service: service, statsService: statsService}
}

type CreateAppointmentRequest struct {
	ClinicID       string `json:"clinicId"`
	PatientID      string `json:"patientId"`
	DoctorID       string `json:"doctorId"`
	ServiceID      string `json:"serviceId"`
	ConversationID string `json:"conversationId"`
	BookingID      string `json:"bookingId"`
	Date           string `json:"date"`
	StartTime      string `json:"startTime"`
	EndTime        string `json:"endTime"`
	Room           string `json:"room"`
	Notes          string `json:"notes"`
	IsWalkin       bool   `json:"isWalkin"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateAppointmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Date == "" || req.StartTime == "" || req.EndTime == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Date, start time, and end time are required"})
	}

	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid start time format"})
	}
	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid end time format"})
	}

	queueNum := 0
	if req.IsWalkin {
		queueNum, _ = h.service.GetNextQueueNumber(tenantID, req.Date)
	}

	a := &Appointment{
		TenantID:        tenantID,
		ClinicID:        req.ClinicID,
		PatientID:       req.PatientID,
		DoctorID:        req.DoctorID,
		ServiceID:       req.ServiceID,
		ConversationID:  req.ConversationID,
		BookingID:       req.BookingID,
		AppointmentDate: req.Date,
		StartTime:       startTime,
		EndTime:         endTime,
		Room:            req.Room,
		Status:          "scheduled",
		Notes:           req.Notes,
		IsWalkin:        req.IsWalkin,
		QueueNumber:     queueNum,
	}

	if req.IsWalkin {
		a.Status = "arrived"
	}

	// Populate names for notification Flex message
	if a.DoctorID != "" {
		_ = h.service.repo.db.DB.QueryRow(`SELECT COALESCE(name,'') FROM doctors WHERE id = $1`, a.DoctorID).Scan(&a.DoctorName)
	}
	if a.ServiceID != "" {
		_ = h.service.repo.db.DB.QueryRow(`SELECT COALESCE(name,'') FROM clinic_services WHERE id = $1`, a.ServiceID).Scan(&a.ServiceName)
	}
	if a.PatientID != "" {
		_ = h.service.repo.db.DB.QueryRow(`SELECT COALESCE(first_name || ' ' || last_name,'') FROM patients WHERE id = $1`, a.PatientID).Scan(&a.PatientName)
	}

	if err := h.service.Create(a); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create appointment: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(a)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	date := c.Query("date")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	patientID := c.Query("patientId")

	if patientID != "" {
		appointments, err := h.service.ListByPatient(tenantID, patientID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch appointments: " + err.Error()})
		}
		return c.JSON(scopeAppointments(c, appointments))
	}

	// Date range query (for calendar views)
	if startDate != "" && endDate != "" {
		appointments, err := h.service.ListByDateRange(tenantID, startDate, endDate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch appointments: " + err.Error()})
		}
		return c.JSON(scopeAppointments(c, appointments))
	}

	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	clinicID := c.Query("clinicId")
	var appointments []*Appointment
	var err error
	if clinicID != "" {
		appointments, err = h.service.ListByDateAndClinic(tenantID, date, clinicID)
	} else {
		appointments, err = h.service.ListByDate(tenantID, date)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch appointments: " + err.Error()})
	}

	return c.JSON(scopeAppointments(c, appointments))
}

// scopeAppointments keeps only the logged-in doctor's appointments for doctor
// logins; everyone else gets the full list. Never returns nil.
func scopeAppointments(c *fiber.Ctx, list []*Appointment) []*Appointment {
	out := []*Appointment{}
	doctorID, scoped := middleware.ScopedDoctor(c)
	for _, a := range list {
		if !scoped || (doctorID != "" && a.DoctorID == doctorID) {
			out = append(out, a)
		}
	}
	return out
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	a, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Appointment not found"})
	}

	return c.JSON(a)
}

func (h *Handler) UpdateStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	validStatuses := map[string]bool{
		"scheduled": true, "confirmed": true, "arrived": true,
		"in_progress": true, "completed": true, "cancelled": true, "no_show": true,
	}
	if !validStatuses[req.Status] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid status"})
	}

	if err := h.service.UpdateStatus(tenantID, id, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update status: " + err.Error()})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	a, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Appointment not found"})
	}

	var req CreateAppointmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.PatientID != "" {
		a.PatientID = req.PatientID
	}
	if req.DoctorID != "" {
		a.DoctorID = req.DoctorID
	}
	if req.ServiceID != "" {
		a.ServiceID = req.ServiceID
	}
	if req.Date != "" {
		a.AppointmentDate = req.Date
	}
	if req.StartTime != "" {
		if st, err := time.Parse(time.RFC3339, req.StartTime); err == nil {
			a.StartTime = st
		}
	}
	if req.EndTime != "" {
		if et, err := time.Parse(time.RFC3339, req.EndTime); err == nil {
			a.EndTime = et
		}
	}
	a.Room = req.Room
	a.Notes = req.Notes

	if err := h.service.Update(a); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update appointment: " + err.Error()})
	}

	return c.JSON(a)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete appointment: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) GetTodayStats(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	clinicID := c.Query("clinicId")

	total, completed, waiting, err := h.service.GetTodayStats(tenantID, clinicID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get stats: " + err.Error()})
	}

	return c.JSON(fiber.Map{
		"total":     total,
		"completed": completed,
		"waiting":   waiting,
	})
}

func (h *Handler) GetDashboardStats(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	if h.statsService == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Stats service not configured"})
	}

	stats, err := h.statsService.GetDashboardStats(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get dashboard stats: " + err.Error()})
	}

	return c.JSON(stats)
}

func (h *Handler) GetDashboardStatsByClinic(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	if h.statsService == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Stats service not configured"})
	}

	stats, err := h.statsService.GetDashboardStatsByClinic(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get dashboard stats by clinic: " + err.Error()})
	}

	return c.JSON(stats)
}
