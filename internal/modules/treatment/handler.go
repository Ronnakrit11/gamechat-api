package treatment

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service        *Service
	billingService *BillingService
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func NewHandlerWithBilling(service *Service, billingService *BillingService) *Handler {
	return &Handler{service: service, billingService: billingService}
}

type CreateTreatmentRequest struct {
	PatientID      string  `json:"patientId"`
	DoctorID       string  `json:"doctorId"`
	AppointmentID  string  `json:"appointmentId"`
	ChiefComplaint string  `json:"chiefComplaint"`
	PresentIllness string  `json:"presentIllness"`
	VitalBP        string  `json:"vitalBp"`
	VitalHR        int     `json:"vitalHr"`
	VitalTemp      float64 `json:"vitalTemp"`
	VitalRR        int     `json:"vitalRr"`
	VitalWeight    float64 `json:"vitalWeight"`
	VitalHeight    float64 `json:"vitalHeight"`
	Diagnosis      string  `json:"diagnosis"`
	ICD10Code      string  `json:"icd10Code"`
	TreatmentPlan  string  `json:"treatmentPlan"`
	ProceduresDone string  `json:"proceduresDone"`
	Notes          string  `json:"notes"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateTreatmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}

	t := &TreatmentRecord{
		TenantID:       tenantID,
		PatientID:      req.PatientID,
		DoctorID:       req.DoctorID,
		AppointmentID:  req.AppointmentID,
		ChiefComplaint: req.ChiefComplaint,
		PresentIllness: req.PresentIllness,
		VitalBP:        req.VitalBP,
		VitalHR:        req.VitalHR,
		VitalTemp:      req.VitalTemp,
		VitalRR:        req.VitalRR,
		VitalWeight:    req.VitalWeight,
		VitalHeight:    req.VitalHeight,
		Diagnosis:      req.Diagnosis,
		ICD10Code:      req.ICD10Code,
		TreatmentPlan:  req.TreatmentPlan,
		ProceduresDone: req.ProceduresDone,
		Notes:          req.Notes,
	}

	if err := h.service.Create(t); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create treatment record: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(t)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	t, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Treatment record not found"})
	}

	return c.JSON(t)
}

func (h *Handler) ListByPatient(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")

	if patientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}

	records, err := h.service.ListByPatient(tenantID, patientID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch treatment records: " + err.Error()})
	}

	if records == nil {
		records = []*TreatmentRecord{}
	}

	return c.JSON(records)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	t, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Treatment record not found"})
	}

	var req CreateTreatmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.DoctorID != "" {
		t.DoctorID = req.DoctorID
	}
	t.ChiefComplaint = req.ChiefComplaint
	t.PresentIllness = req.PresentIllness
	t.VitalBP = req.VitalBP
	t.VitalHR = req.VitalHR
	t.VitalTemp = req.VitalTemp
	t.VitalRR = req.VitalRR
	t.VitalWeight = req.VitalWeight
	t.VitalHeight = req.VitalHeight
	t.Diagnosis = req.Diagnosis
	t.ICD10Code = req.ICD10Code
	t.TreatmentPlan = req.TreatmentPlan
	t.ProceduresDone = req.ProceduresDone
	t.Notes = req.Notes

	if err := h.service.Update(t); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update treatment record: " + err.Error()})
	}

	return c.JSON(t)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete treatment record: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) AddImage(c *fiber.Ctx) error {
	treatmentID := c.Params("id")

	var req struct {
		ImageURL  string `json:"imageUrl"`
		ImageType string `json:"imageType"`
		Caption   string `json:"caption"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	img := &TreatmentImage{
		TreatmentRecordID: treatmentID,
		ImageURL:          req.ImageURL,
		ImageType:         req.ImageType,
		Caption:           req.Caption,
	}

	if err := h.service.AddImage(img); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to add image: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(img)
}

func (h *Handler) ListImages(c *fiber.Ctx) error {
	treatmentID := c.Params("id")

	images, err := h.service.ListImages(treatmentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch images: " + err.Error()})
	}

	if images == nil {
		images = []*TreatmentImage{}
	}

	return c.JSON(images)
}

func (h *Handler) DeleteImage(c *fiber.Ctx) error {
	imageID := c.Params("imageId")

	if err := h.service.DeleteImage(imageID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete image: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

type GenerateInvoiceRequest struct {
	VatRate float64 `json:"vatRate"`
}

func (h *Handler) GenerateInvoice(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	treatmentID := c.Params("id")

	if h.billingService == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Billing service not configured"})
	}

	var req GenerateInvoiceRequest
	if err := c.BodyParser(&req); err != nil {
		req.VatRate = 7 // default VAT 7%
	}

	invoice, err := h.billingService.GenerateInvoice(tenantID, treatmentID, req.VatRate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to generate invoice: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(invoice)
}
