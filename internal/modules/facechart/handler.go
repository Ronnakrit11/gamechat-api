package facechart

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

type CreateFaceChartRequest struct {
	PatientID       string `json:"patientId"`
	TemplateType    string `json:"templateType"`
	AnnotationsJSON string `json:"annotationsJson"`
	ImageURL        string `json:"imageUrl"`
	Notes           string `json:"notes"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	visitID := c.Params("id")

	var req CreateFaceChartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	fc := &FaceChart{
		TenantID:        tenantID,
		VisitID:         visitID,
		PatientID:       req.PatientID,
		TemplateType:    req.TemplateType,
		AnnotationsJSON: req.AnnotationsJSON,
		ImageURL:        req.ImageURL,
		Notes:           req.Notes,
	}

	if fc.TemplateType == "" {
		fc.TemplateType = "face_front"
	}
	if fc.AnnotationsJSON == "" {
		fc.AnnotationsJSON = "[]"
	}

	if err := h.service.Create(fc); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create face chart: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fc)
}

func (h *Handler) ListByVisit(c *fiber.Ctx) error {
	visitID := c.Params("id")

	charts, err := h.service.ListByVisit(visitID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch face charts: " + err.Error()})
	}
	if charts == nil {
		charts = []*FaceChart{}
	}
	return c.JSON(charts)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	chartID := c.Params("chartId")

	var req CreateFaceChartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	fc := &FaceChart{
		ID:              chartID,
		TenantID:        tenantID,
		TemplateType:    req.TemplateType,
		AnnotationsJSON: req.AnnotationsJSON,
		ImageURL:        req.ImageURL,
		Notes:           req.Notes,
	}

	if err := h.service.Update(fc); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update face chart: " + err.Error()})
	}

	return c.JSON(fc)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	chartID := c.Params("chartId")

	if err := h.service.Delete(tenantID, chartID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete face chart: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
