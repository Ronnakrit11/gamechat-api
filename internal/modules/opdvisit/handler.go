package opdvisit

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateVisitRequest struct {
	PatientID      string  `json:"patientId"`
	DoctorID       string  `json:"doctorId"`
	AppointmentID  string  `json:"appointmentId"`
	VisitDate      string  `json:"visitDate"`
	VisitType      string  `json:"visitType"`
	ChiefComplaint string  `json:"chiefComplaint"`
	PresentIllness string  `json:"presentIllness"`
	PhysicalExam   string  `json:"physicalExam"`
	VitalBP        string  `json:"vitalBp"`
	VitalHR        int     `json:"vitalHr"`
	VitalTemp      float64 `json:"vitalTemp"`
	VitalRR        int     `json:"vitalRr"`
	VitalSpO2      float64 `json:"vitalSpO2"`
	VitalWeight    float64 `json:"vitalWeight"`
	VitalHeight    float64 `json:"vitalHeight"`
	VitalBMI       float64 `json:"vitalBmi"`
	Diagnosis      string  `json:"diagnosis"`
	ICD10Code      string  `json:"icd10Code"`
	TreatmentPlan  string  `json:"treatmentPlan"`
	ProceduresDone string  `json:"proceduresDone"`
	DoctorFee      float64 `json:"doctorFee"`
	Notes          string  `json:"notes"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateVisitRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}

	visitDate := req.VisitDate
	if visitDate == "" {
		visitDate = "now"
	}

	v := &OPDVisit{
		TenantID:       tenantID,
		PatientID:      req.PatientID,
		DoctorID:       req.DoctorID,
		AppointmentID:  req.AppointmentID,
		VisitDate:      visitDate,
		VisitType:      req.VisitType,
		ChiefComplaint: req.ChiefComplaint,
		PresentIllness: req.PresentIllness,
		PhysicalExam:   req.PhysicalExam,
		VitalBP:        req.VitalBP,
		VitalHR:        req.VitalHR,
		VitalTemp:      req.VitalTemp,
		VitalRR:        req.VitalRR,
		VitalSpO2:      req.VitalSpO2,
		VitalWeight:    req.VitalWeight,
		VitalHeight:    req.VitalHeight,
		VitalBMI:       req.VitalBMI,
		Diagnosis:      req.Diagnosis,
		ICD10Code:      req.ICD10Code,
		TreatmentPlan:  req.TreatmentPlan,
		ProceduresDone: req.ProceduresDone,
		DoctorFee:      req.DoctorFee,
		Status:         "in_progress",
		Notes:          req.Notes,
	}

	// A doctor login always creates visits under its own doctor
	if doctorID, scoped := middleware.ScopedDoctor(c); scoped {
		v.DoctorID = doctorID
	}

	if v.VisitType == "" {
		v.VisitType = "new"
	}
	if v.VisitDate == "now" {
		v.VisitDate = ""
	}

	if err := h.service.Create(v); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create visit: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(v)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	v, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Visit not found"})
	}
	return c.JSON(v)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	date := c.Query("date")
	patientID := c.Query("patientId")
	status := c.Query("status")

	visits, err := h.service.List(tenantID, date, patientID, status)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch visits: " + err.Error()})
	}
	return c.JSON(scopeVisits(c, visits))
}

// scopeVisits keeps only the logged-in doctor's visits for doctor logins.
func scopeVisits(c *fiber.Ctx, list []*OPDVisit) []*OPDVisit {
	out := []*OPDVisit{}
	doctorID, scoped := middleware.ScopedDoctor(c)
	for _, v := range list {
		if !scoped || (doctorID != "" && v.DoctorID == doctorID) {
			out = append(out, v)
		}
	}
	return out
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	v, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Visit not found"})
	}

	var req CreateVisitRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if _, scoped := middleware.ScopedDoctor(c); req.DoctorID != "" && !scoped {
		v.DoctorID = req.DoctorID
	}
	v.VisitType = req.VisitType
	v.ChiefComplaint = req.ChiefComplaint
	v.PresentIllness = req.PresentIllness
	v.PhysicalExam = req.PhysicalExam
	v.VitalBP = req.VitalBP
	v.VitalHR = req.VitalHR
	v.VitalTemp = req.VitalTemp
	v.VitalRR = req.VitalRR
	v.VitalSpO2 = req.VitalSpO2
	v.VitalWeight = req.VitalWeight
	v.VitalHeight = req.VitalHeight
	v.VitalBMI = req.VitalBMI
	v.Diagnosis = req.Diagnosis
	v.ICD10Code = req.ICD10Code
	v.TreatmentPlan = req.TreatmentPlan
	v.ProceduresDone = req.ProceduresDone
	v.DoctorFee = req.DoctorFee
	v.Notes = req.Notes

	if err := h.service.Update(v); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update visit: " + err.Error()})
	}

	return c.JSON(v)
}

func (h *Handler) Complete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		PaymentMethod string `json:"paymentMethod"`
		BankAccountID string `json:"bankAccountId"`
	}
	_ = c.BodyParser(&req) // body is optional; defaults to cash

	pay := PaymentInfo{Method: req.PaymentMethod, BankAccountID: req.BankAccountID}
	if adminName, ok := c.Locals("adminName").(string); ok {
		pay.CreatedBy = adminName
	}

	totalDF, err := h.service.CompleteWithAutoDF(tenantID, id, pay)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to complete visit: " + err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "doctorFee": totalDF})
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

	if err := h.service.UpdateStatus(tenantID, id, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update status: " + err.Error()})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete visit: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

// --- Visit Services ---

func (h *Handler) AddServiceItem(c *fiber.Ctx) error {
	visitID := c.Params("id")

	var req struct {
		ServiceID     string  `json:"serviceId"`
		ServiceName   string  `json:"serviceName"`
		Price         float64 `json:"price"`
		DoctorFee     float64 `json:"doctorFee"`
		DoctorFeeType string  `json:"doctorFeeType"`
		Notes         string  `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	vs := &OPDVisitService{
		VisitID:       visitID,
		ServiceID:     req.ServiceID,
		ServiceName:   req.ServiceName,
		Price:         req.Price,
		DoctorFee:     req.DoctorFee,
		DoctorFeeType: req.DoctorFeeType,
		Notes:         req.Notes,
	}

	if err := h.service.AddService(vs); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to add service: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(vs)
}

func (h *Handler) ListServiceItems(c *fiber.Ctx) error {
	visitID := c.Params("id")

	services, err := h.service.ListServices(visitID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch services: " + err.Error()})
	}
	if services == nil {
		services = []*OPDVisitService{}
	}
	return c.JSON(services)
}

func (h *Handler) DeleteServiceItem(c *fiber.Ctx) error {
	visitID := c.Params("id")
	itemID := c.Params("itemId")

	if err := h.service.DeleteService(visitID, itemID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete service: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

// Timeline
func (h *Handler) Timeline(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Params("patientId")

	visits, err := h.service.GetTimeline(tenantID, patientID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch timeline: " + err.Error()})
	}
	return c.JSON(scopeVisits(c, visits))
}
