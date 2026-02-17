package aisettings

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service        *Service
	aiReplyService *AIReplyService
}

func NewHandler(service *Service, aiReplyService *AIReplyService) *Handler {
	return &Handler{
		service:        service,
		aiReplyService: aiReplyService,
	}
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	items, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to list AI settings",
		})
	}

	if items == nil {
		items = []*AISettings{}
	}

	return c.JSON(items)
}

func (h *Handler) GetByChannel(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	channelType := c.Params("channelType")
	channelID := c.Params("channelId")

	item, err := h.service.GetByChannel(tenantID, channelType, channelID)
	if err != nil {
		// Return default settings if not found
		return c.JSON(&AISettings{
			TenantID:     tenantID,
			ChannelType:  channelType,
			ChannelID:    channelID,
			Enabled:      false,
			SystemPrompt: "",
			Model:        "gpt-4o-mini",
		})
	}

	return c.JSON(item)
}

type UpsertRequest struct {
	Enabled      bool   `json:"enabled"`
	SystemPrompt string `json:"systemPrompt"`
	Model        string `json:"model"`
}

func (h *Handler) Upsert(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	channelType := c.Params("channelType")
	channelID := c.Params("channelId")

	var req UpsertRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Model == "" {
		req.Model = "gpt-4o-mini"
	}

	item := &AISettings{
		TenantID:     tenantID,
		ChannelType:  channelType,
		ChannelID:    channelID,
		Enabled:      req.Enabled,
		SystemPrompt: req.SystemPrompt,
		Model:        req.Model,
	}

	if err := h.service.Upsert(item); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save AI settings",
		})
	}

	return c.JSON(item)
}

type TestRequest struct {
	ChannelType string `json:"channelType"`
	ChannelID   string `json:"channelId"`
	Message     string `json:"message"`
}

func (h *Handler) Test(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	var req TestRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Message == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Message is required",
		})
	}

	reply, err := h.aiReplyService.GenerateReply(c.Context(), tenantID, req.ChannelType, req.ChannelID, req.Message)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "AI reply failed: " + err.Error(),
		})
	}

	if reply == "" {
		return c.JSON(fiber.Map{
			"reply":   "",
			"message": "ไม่มีข้อมูลความรู้สำหรับช่องทางนี้ หรือ AI ไม่สามารถตอบได้",
		})
	}

	return c.JSON(fiber.Map{
		"reply": reply,
	})
}

func (h *Handler) ToggleAI(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	conversationID := c.Params("id")

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := h.service.UpdateAIAutoReplyEnabled(tenantID, conversationID, req.Enabled); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update AI auto-reply status",
		})
	}

	return c.JSON(fiber.Map{
		"id":                  conversationID,
		"aiAutoReplyEnabled": req.Enabled,
	})
}
