package referral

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
	PatientID       string `json:"patientId"`
	DoctorID        string `json:"doctorId"`
	VisitID         string `json:"visitId"`
	PatientName     string `json:"patientName"`
	PatientAge      int    `json:"patientAge"`
	PatientGender   string `json:"patientGender"`
	PatientAddress  string `json:"patientAddress"`
	PatientPhone    string `json:"patientPhone"`
	InsuranceInfo   string `json:"insuranceInfo"`
	ReferToHospital string `json:"referToHospital"`
	ChiefComplaint  string `json:"chiefComplaint"`
	PresentIllness  string `json:"presentIllness"`
	ChronicDiseases string `json:"chronicDiseases"`
	Allergies       string `json:"allergies"`
	KeyFindings     string `json:"keyFindings"`
	TreatmentGiven  string `json:"treatmentGiven"`
	ReferralReason  string `json:"referralReason"`
	Attachments     string `json:"attachments"`
	DoctorName      string `json:"doctorName"`
	DoctorLicenseNo string `json:"doctorLicenseNo"`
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

	ref := &Referral{
		TenantID:        tenantID,
		PatientID:       req.PatientID,
		DoctorID:        req.DoctorID,
		VisitID:         req.VisitID,
		PatientName:     req.PatientName,
		PatientAge:      req.PatientAge,
		PatientGender:   req.PatientGender,
		PatientAddress:  req.PatientAddress,
		PatientPhone:    req.PatientPhone,
		InsuranceInfo:   req.InsuranceInfo,
		ReferToHospital: req.ReferToHospital,
		ChiefComplaint:  req.ChiefComplaint,
		PresentIllness:  req.PresentIllness,
		ChronicDiseases: req.ChronicDiseases,
		Allergies:       req.Allergies,
		KeyFindings:     req.KeyFindings,
		TreatmentGiven:  req.TreatmentGiven,
		ReferralReason:  req.ReferralReason,
		Attachments:     req.Attachments,
		DoctorName:      req.DoctorName,
		DoctorLicenseNo: req.DoctorLicenseNo,
	}

	if err := h.service.Create(ref); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(ref)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")

	var results []*Referral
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
		results = []*Referral{}
	}
	return c.JSON(results)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")
	ref, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Not found"})
	}
	return c.JSON(ref)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}
