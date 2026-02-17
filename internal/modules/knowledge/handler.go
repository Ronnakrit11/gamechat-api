package knowledge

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

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	items, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if items == nil {
		items = []*KnowledgeItem{}
	}

	return c.JSON(items)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var req struct {
		Title          string   `json:"title"`
		Keywords       []string `json:"keywords"`
		AnswerText     string   `json:"answerText"`
		AnswerImageURL string   `json:"answerImageUrl"`
		IsActive       *bool    `json:"isActive"`
		SortOrder      int      `json:"sortOrder"`
		ChannelID      string   `json:"channelId"`
		ChannelType    string   `json:"channelType"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "title is required"})
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	item := &KnowledgeItem{
		TenantID:       tenantID,
		ChannelID:      req.ChannelID,
		ChannelType:    req.ChannelType,
		Title:          req.Title,
		Keywords:       req.Keywords,
		AnswerText:     req.AnswerText,
		AnswerImageURL: req.AnswerImageURL,
		IsActive:       isActive,
		SortOrder:      req.SortOrder,
	}

	if err := h.service.Create(item); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id is required"})
	}

	// Check if item exists
	existing, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "knowledge item not found"})
	}

	var req struct {
		Title          string   `json:"title"`
		Keywords       []string `json:"keywords"`
		AnswerText     string   `json:"answerText"`
		AnswerImageURL string   `json:"answerImageUrl"`
		IsActive       *bool    `json:"isActive"`
		SortOrder      int      `json:"sortOrder"`
		ChannelID      *string  `json:"channelId"`
		ChannelType    *string  `json:"channelType"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Title != "" {
		existing.Title = req.Title
	}
	if req.Keywords != nil {
		existing.Keywords = req.Keywords
	}
	if req.AnswerText != "" {
		existing.AnswerText = req.AnswerText
	}
	existing.AnswerImageURL = req.AnswerImageURL
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	existing.SortOrder = req.SortOrder
	if req.ChannelID != nil {
		existing.ChannelID = *req.ChannelID
	}
	if req.ChannelType != nil {
		existing.ChannelType = *req.ChannelType
	}

	if err := h.service.Update(existing); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// Re-fetch to get updated data
	updated, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.JSON(existing)
	}

	return c.JSON(updated)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id is required"})
	}

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
