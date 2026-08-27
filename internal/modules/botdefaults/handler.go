package botdefaults

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	items, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to list bot defaults",
		})
	}

	if items == nil {
		items = []*BotDefault{}
	}

	return c.JSON(items)
}

type UpsertRequest struct {
	BotEnabled bool `json:"botEnabled"`
	AIEnabled  bool `json:"aiEnabled"`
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

	item := &BotDefault{
		TenantID:    tenantID,
		ChannelType: channelType,
		ChannelID:   channelID,
		BotEnabled:  req.BotEnabled,
		AIEnabled:   req.AIEnabled,
	}

	if err := h.service.Upsert(item); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save bot defaults",
		})
	}

	return c.JSON(item)
}

// ApplyToExisting overwrites bot_enabled/ai_auto_reply_enabled on every conversation
// already belonging to this channel account with the currently saved default —
// otherwise a default only affects conversations created after it was saved.
func (h *Handler) ApplyToExisting(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	channelType := c.Params("channelType")
	channelID := c.Params("channelId")

	saved, err := h.service.GetByChannel(tenantID, channelType, channelID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No saved default found for this channel — please save it first",
		})
	}

	count, err := h.service.ApplyToExisting(tenantID, channelType, channelID, saved.BotEnabled, saved.AIEnabled)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to apply default to existing conversations",
		})
	}

	return c.JSON(fiber.Map{
		"updatedCount": count,
		"botEnabled":   saved.BotEnabled,
		"aiEnabled":    saved.AIEnabled,
	})
}
