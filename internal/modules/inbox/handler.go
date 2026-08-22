package inbox

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/admin"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
)

type Handler struct {
	service      *Service
	lineService  *line.Service
	adminService *admin.Service
	aiService    *AIService
}

func NewHandler(service *Service, lineService *line.Service, adminService *admin.Service, aiService *AIService) *Handler {
	return &Handler{
		service:      service,
		lineService:  lineService,
		adminService: adminService,
		aiService:    aiService,
	}
}

func (h *Handler) SummarizeOrder(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id is required"})
	}

	summary, err := h.aiService.SummarizeOrder(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"summary": summary,
	})
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	userID := c.Locals("userId").(string)
	userType, _ := c.Locals("userType").(string)

	status := c.Query("status")
	_ = c.Query("lineAccountId") // unused but kept for API compatibility

	var conversations []*Conversation
	var err error

	// Check if user is an admin (sub-user)
	if userType == "admin" {
		// Get assigned channels for this admin
		lineIDs, _ := h.adminService.GetAssignedChannelIDs(userID, "line")
		wasenderIDs, _ := h.adminService.GetAssignedChannelIDs(userID, "wasender")
		tiktokshopIDs, _ := h.adminService.GetAssignedChannelIDs(userID, "tiktokshop")
		facebookIDs, _ := h.adminService.GetAssignedChannelIDs(userID, "facebook")
		instagramIDs, _ := h.adminService.GetAssignedChannelIDs(userID, "instagram")
		telegramIDs, _ := h.adminService.GetAssignedChannelIDs(userID, "telegram")
		wahaIDs, _ := h.adminService.GetAssignedChannelIDs(userID, "waha")

		conversations, err = h.service.ListForAdmin(tenantID, lineIDs, wasenderIDs, tiktokshopIDs, facebookIDs, instagramIDs, telegramIDs, wahaIDs)
	} else {
		// Main user sees only their own channels' conversations
		conversations, err = h.service.ListByUserID(userID, status)
	}

	if err != nil {
		log.Printf("Failed to fetch conversations: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch conversations: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"conversations": conversations,
		"total":         len(conversations),
	})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	conversation, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Conversation not found",
		})
	}

	return c.JSON(conversation)
}

func (h *Handler) UpdateStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Status != "open" && req.Status != "closed" && req.Status != "pending" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid status",
		})
	}

	conversation, err := h.service.UpdateStatus(tenantID, id, req.Status)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.JSON(conversation)
}

func (h *Handler) MarkAsRead(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.MarkAsRead(tenantID, id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) SendTypingIndicator(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.lineService.SendTypingIndicator(id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) UpdateCustomName(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		CustomName string `json:"customName"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if err := h.service.UpdateCustomName(tenantID, id, req.CustomName); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"id":         id,
		"customName": req.CustomName,
	})
}

func (h *Handler) ToggleBot(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if err := h.service.UpdateBotEnabled(tenantID, id, req.Enabled); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"id":         id,
		"botEnabled": req.Enabled,
	})
}
