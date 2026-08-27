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
