package consentform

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

type CreateRequest struct {
	PatientID          string `json:"patientId"`
	DoctorID           string `json:"doctorId"`
	VisitID            string `json:"visitId"`
	PatientName        string `json:"patientName"`
	ConsentDate        string `json:"consentDate"`
	ProcedureName      string `json:"procedureName"`
	ProcedureObjective string `json:"procedureObjective"`
	Risks              string `json:"risks"`
	Alternatives       string `json:"alternatives"`
	AfterCare          string `json:"afterCare"`
	IsConsented        bool   `json:"isConsented"`
	DeclineReason      string `json:"declineReason"`
	DoctorName         string `json:"doctorName"`
	DoctorLicenseNo    string `json:"doctorLicenseNo"`
	WitnessName        string `json:"witnessName"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.PatientID == "" || req.DoctorID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "patientId and doctorId are required"})
	}

	cf := &ConsentForm{
		TenantID:           tenantID,
		PatientID:          req.PatientID,
		DoctorID:           req.DoctorID,
		VisitID:            req.VisitID,
		PatientName:        req.PatientName,
		ConsentDate:        req.ConsentDate,
		ProcedureName:      req.ProcedureName,
		ProcedureObjective: req.ProcedureObjective,
		Risks:              req.Risks,
		Alternatives:       req.Alternatives,
		AfterCare:          req.AfterCare,
		IsConsented:        req.IsConsented,
		DeclineReason:      req.DeclineReason,
		DoctorName:         req.DoctorName,
		DoctorLicenseNo:    req.DoctorLicenseNo,
		WitnessName:        req.WitnessName,
	}

	if err := h.service.Create(cf); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(cf)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")

	var results []*ConsentForm
	var err error
	if patientID != "" {
		results, err = h.service.ListByPatient(tenantID, patientID)
	} else {
		results, err = h.service.List(tenantID)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	if results == nil {
		results = []*ConsentForm{}
	}
	return c.JSON(results)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")
	cf, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Not found"})
	}
	return c.JSON(cf)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}
