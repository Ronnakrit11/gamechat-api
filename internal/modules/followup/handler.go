package followup

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateFlowRequest struct {
	LineAccountID    string `json:"lineAccountId"`
	Name             string `json:"name"`
	MessageText      string `json:"messageText"`
	ImageURL         string `json:"imageUrl"`
	MaxPushes        int    `json:"maxPushes"`
	IntervalMinutes  int    `json:"intervalMinutes"`
	AllowedStartHour int    `json:"allowedStartHour"`
	AllowedEndHour   int    `json:"allowedEndHour"`
}

type UpdateFlowRequest struct {
	LineAccountID    string `json:"lineAccountId"`
	Name             string `json:"name"`
	MessageText      string `json:"messageText"`
	ImageURL         string `json:"imageUrl"`
	MaxPushes        int    `json:"maxPushes"`
	IntervalMinutes  int    `json:"intervalMinutes"`
	AllowedStartHour int    `json:"allowedStartHour"`
	AllowedEndHour   int    `json:"allowedEndHour"`
	IsActive         *bool  `json:"isActive"`
}

type PaymentStatusRequest struct {
	Status        string `json:"status"`
	LineAccountID string `json:"lineAccountId"`
}

func (h *Handler) ListFlows(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	flows, err := h.service.ListFlows(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to list flows"})
	}
	if flows == nil {
		flows = []*FollowUpFlow{}
	}
	return c.JSON(flows)
}

func (h *Handler) CreateFlow(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	var req CreateFlowRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}

	if req.Name == "" || req.LineAccountID == "" {
		return c.Status(400).JSON(fiber.Map{"message": "name and lineAccountId are required"})
	}

	if req.MaxPushes <= 0 {
		req.MaxPushes = 3
	}
	if req.IntervalMinutes <= 0 {
		req.IntervalMinutes = 60
	}
	if req.AllowedEndHour == 0 {
		req.AllowedEndHour = 21
	}

	flow := &FollowUpFlow{
		TenantID:         tenantID,
		LineAccountID:    req.LineAccountID,
		Name:             req.Name,
		MessageText:      req.MessageText,
		ImageURL:         req.ImageURL,
		MaxPushes:        req.MaxPushes,
		IntervalMinutes:  req.IntervalMinutes,
		AllowedStartHour: req.AllowedStartHour,
		AllowedEndHour:   req.AllowedEndHour,
		IsActive:         true,
	}

	created, err := h.service.CreateFlow(flow)
	if err != nil {
		log.Printf("[CreateFlow] ERROR: %v | tenantID=%s lineAccountID=%s name=%s", err, tenantID, req.LineAccountID, req.Name)
		return c.Status(500).JSON(fiber.Map{"message": "Failed to create flow", "error": err.Error()})
	}

	return c.Status(201).JSON(created)
}

func (h *Handler) UpdateFlow(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	flowID := c.Params("id")

	var req UpdateFlowRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}

	existing, err := h.service.GetFlow(tenantID, flowID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Flow not found"})
	}

	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.LineAccountID != "" {
		existing.LineAccountID = req.LineAccountID
	}
	if req.MessageText != "" {
		existing.MessageText = req.MessageText
	}
	existing.ImageURL = req.ImageURL
	if req.MaxPushes > 0 {
		existing.MaxPushes = req.MaxPushes
	}
	if req.IntervalMinutes > 0 {
		existing.IntervalMinutes = req.IntervalMinutes
	}
	existing.AllowedStartHour = req.AllowedStartHour
	if req.AllowedEndHour > 0 {
		existing.AllowedEndHour = req.AllowedEndHour
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	updated, err := h.service.UpdateFlow(existing)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to update flow"})
	}

	return c.JSON(updated)
}

func (h *Handler) DeleteFlow(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	flowID := c.Params("id")

	if err := h.service.DeleteFlow(tenantID, flowID); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to delete flow"})
	}

	return c.SendStatus(204)
}

func (h *Handler) GetPaymentStatus(c *fiber.Ctx) error {
	conversationID := c.Params("id")

	fu, err := h.service.GetPaymentStatus(conversationID)
	if err != nil {
		// No follow-up exists yet
		return c.JSON(fiber.Map{"paymentStatus": "none", "pushCount": 0, "isActive": false})
	}

	return c.JSON(fiber.Map{
		"paymentStatus": fu.PaymentStatus,
		"pushCount":     fu.PushCount,
		"isActive":      fu.IsActive,
		"lastPushedAt":  fu.LastPushedAt,
		"flowId":        fu.FlowID,
	})
}

func (h *Handler) SetPaymentStatus(c *fiber.Ctx) error {
	conversationID := c.Params("id")

	var req PaymentStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}

	if req.Status != "paid" && req.Status != "pending" {
		return c.Status(400).JSON(fiber.Map{"message": "status must be 'paid' or 'pending'"})
	}

	if req.Status == "pending" && req.LineAccountID == "" {
		return c.Status(400).JSON(fiber.Map{"message": "lineAccountId is required for pending status"})
	}

	if err := h.service.SetPaymentStatus(conversationID, req.LineAccountID, req.Status); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"status": req.Status})
}
