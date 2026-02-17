package telegramnotify

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type SaveSettingsRequest struct {
	BotToken  string `json:"botToken"`
	ChatID    string `json:"chatId"`
	IsEnabled bool   `json:"isEnabled"`
}

type TestConnectionRequest struct {
	BotToken string `json:"botToken"`
	ChatID   string `json:"chatId"`
}

// GetSettings returns telegram notification settings for the tenant
func (h *Handler) GetSettings(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only owner can access this
	if userType != "user" || role != "owner" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only owner can access telegram notification settings",
		})
	}

	settings, err := h.service.GetSettings(tenantID)
	if err != nil {
		// Return empty settings if not found
		return c.JSON(fiber.Map{
			"botToken":  "",
			"chatId":    "",
			"isEnabled": false,
		})
	}

	return c.JSON(settings)
}

// SaveSettings saves telegram notification settings
func (h *Handler) SaveSettings(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only owner can access this
	if userType != "user" || role != "owner" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only owner can manage telegram notification settings",
		})
	}

	var req SaveSettingsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	settings, err := h.service.SaveSettings(tenantID, req.BotToken, req.ChatID, req.IsEnabled)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(settings)
}

// DeleteSettings deletes telegram notification settings
func (h *Handler) DeleteSettings(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only owner can access this
	if userType != "user" || role != "owner" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only owner can manage telegram notification settings",
		})
	}

	err := h.service.DeleteSettings(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete settings",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Settings deleted successfully",
	})
}

// TestConnection tests the Telegram bot connection
func (h *Handler) TestConnection(c *fiber.Ctx) error {
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only owner can access this
	if userType != "user" || role != "owner" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only owner can test telegram connection",
		})
	}

	var req TestConnectionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.BotToken == "" || req.ChatID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Bot token and chat ID are required",
		})
	}

	err := h.service.TestConnection(req.BotToken, req.ChatID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to send test message: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Test message sent successfully",
	})
}
