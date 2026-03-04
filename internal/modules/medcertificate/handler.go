package medcertificate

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
	PatientID      string `json:"patientId"`
	DoctorID       string `json:"doctorId"`
	VisitID        string `json:"visitId"`
	PatientName    string `json:"patientName"`
	PatientIDCard  string `json:"patientIdCard"`
	PatientDOB     string `json:"patientDob"`
	PatientAge     int    `json:"patientAge"`
	PatientGender  string `json:"patientGender"`
	PatientPhone   string `json:"patientPhone"`
	DoctorName     string `json:"doctorName"`
	DoctorLicenseNo string `json:"doctorLicenseNo"`
	Diagnosis      string `json:"diagnosis"`
	DoctorOpinion  string `json:"doctorOpinion"`
	ChiefComplaint string `json:"chiefComplaint"`
	CanWork        bool   `json:"canWork"`
	RestDays       int    `json:"restDays"`
	RestStartDate  string `json:"restStartDate"`
	RestEndDate    string `json:"restEndDate"`
	OtherAdvice    string `json:"otherAdvice"`
	Purpose        string `json:"purpose"`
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

	mc := &MedicalCertificate{
		TenantID:        tenantID,
		PatientID:       req.PatientID,
		DoctorID:        req.DoctorID,
		VisitID:         req.VisitID,
		PatientName:     req.PatientName,
		PatientIDCard:   req.PatientIDCard,
		PatientDOB:      req.PatientDOB,
		PatientAge:      req.PatientAge,
		PatientGender:   req.PatientGender,
		PatientPhone:    req.PatientPhone,
		DoctorName:      req.DoctorName,
		DoctorLicenseNo: req.DoctorLicenseNo,
		Diagnosis:       req.Diagnosis,
		DoctorOpinion:   req.DoctorOpinion,
		ChiefComplaint:  req.ChiefComplaint,
		CanWork:         req.CanWork,
		RestDays:        req.RestDays,
		RestStartDate:   req.RestStartDate,
		RestEndDate:     req.RestEndDate,
		OtherAdvice:     req.OtherAdvice,
		Purpose:         req.Purpose,
	}

	if err := h.service.Create(mc); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(mc)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")

	var results []*MedicalCertificate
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
		results = []*MedicalCertificate{}
	}
	return c.JSON(results)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")
	mc, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Not found"})
	}
	return c.JSON(mc)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}
