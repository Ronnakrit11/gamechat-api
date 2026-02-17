package message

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
	conversationID := c.Params("id")

	messages, err := h.service.List(tenantID, conversationID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch messages",
		})
	}

	return c.JSON(fiber.Map{
		"messages": messages,
		"total":    len(messages),
	})
}

func (h *Handler) Send(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	conversationID := c.Params("id")

	// Get admin name from context (set by auth middleware)
	adminName := c.Locals("adminName")
	var senderName string
	if adminName != nil {
		senderName = adminName.(string)
	}

	var req struct {
		Content  string `json:"content"`
		ImageURL string `json:"imageUrl"`
		Platform string `json:"platform"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Content == "" && req.ImageURL == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Content or imageUrl is required",
		})
	}

	message, err := h.service.Send(tenantID, conversationID, req.Content, req.ImageURL, req.Platform, senderName)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(message)
}
