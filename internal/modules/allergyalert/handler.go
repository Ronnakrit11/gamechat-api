package allergyalert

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

type CreateAlertRequest struct {
	PatientID string `json:"patientId"`
	AlertType string `json:"alertType"`
	Name      string `json:"name"`
	Severity  string `json:"severity"`
	Reaction  string `json:"reaction"`
	Notes     string `json:"notes"`
	IsActive  bool   `json:"isActive"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Params("patientId")

	var req CreateAlertRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Alert name is required"})
	}

	a := &AllergyAlert{
		TenantID:  tenantID,
		PatientID: patientID,
		AlertType: req.AlertType,
		Name:      req.Name,
		Severity:  req.Severity,
		Reaction:  req.Reaction,
		Notes:     req.Notes,
		IsActive:  true,
	}

	if err := h.service.Create(a); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create alert: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(a)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Params("patientId")

	alerts, err := h.service.ListByPatient(tenantID, patientID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch alerts: " + err.Error()})
	}
	if alerts == nil {
		alerts = []*AllergyAlert{}
	}
	return c.JSON(alerts)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	alertID := c.Params("alertId")

	var req CreateAlertRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	a := &AllergyAlert{
		ID:        alertID,
		TenantID:  tenantID,
		AlertType: req.AlertType,
		Name:      req.Name,
		Severity:  req.Severity,
		Reaction:  req.Reaction,
		Notes:     req.Notes,
		IsActive:  req.IsActive,
	}

	if err := h.service.Update(a); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update alert: " + err.Error()})
	}

	return c.JSON(a)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	alertID := c.Params("alertId")

	if err := h.service.Delete(tenantID, alertID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete alert: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
