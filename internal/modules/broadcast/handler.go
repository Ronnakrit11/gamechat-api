package broadcast

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Broadcast(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	var req BroadcastRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	isLine := req.ChannelType == "" || req.ChannelType == "line"

	if isLine && req.LineAccountID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "LINE Account ID is required"})
	}
	if !isLine && req.ChannelID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Channel ID is required"})
	}
	if !isLine && req.MessageType == "flex" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Flex message is only supported for LINE"})
	}
	if req.MessageType == "template" && req.ChannelType != "facebook" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Template card message is only supported for Facebook"})
	}

	switch req.MessageType {
	case "flex":
		if req.FlexJSON == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Flex JSON is required for flex message type"})
		}
	case "template":
		if req.TemplateTitle == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Template title is required"})
		}
		if req.TemplateButtonURL != "" && req.TemplateButtonText == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Button text is required when a button URL is set"})
		}
	default:
		if req.Message == "" && req.ImageURL == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Message or image URL is required"})
		}
	}

	var result *BroadcastResult
	var err error
	if isLine {
		result, err = h.service.BroadcastByTag(tenantID, &req)
	} else {
		result, err = h.service.BroadcastByChannel(tenantID, &req)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(result)
}

func (h *Handler) GetAudience(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	tagID := c.Query("tagId")
	channelType := c.Query("channelType")
	channelID := c.Query("channelId")

	if channelType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "channelType is required"})
	}

	members, err := h.service.GetAudience(tenantID, tagID, channelType, channelID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if members == nil {
		members = []*AudienceMember{}
	}

	return c.JSON(fiber.Map{"members": members})
}

func (h *Handler) ListHistory(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	lineAccountID := c.Query("lineAccountId")
	channelType := c.Query("channelType")
	channelID := c.Query("channelId")

	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	var histories []*BroadcastHistory
	var total int
	var err error

	if channelType != "" && channelID != "" {
		histories, total, err = h.service.ListHistoryByChannel(tenantID, channelType, channelID, limit, offset)
	} else if lineAccountID != "" {
		histories, total, err = h.service.ListHistoryByLineAccount(tenantID, lineAccountID, limit, offset)
	} else {
		histories, total, err = h.service.ListHistory(tenantID, limit, offset)
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if histories == nil {
		histories = []*BroadcastHistory{}
	}

	return c.JSON(fiber.Map{
		"history": histories,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

func (h *Handler) GetQuotas(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userID := c.Locals("userId").(string)
	role, _ := c.Locals("role").(string)

	var quotas []*LineAccountQuota
	var err error

	// Owner sees all LINE accounts, users see only their own
	if role == "owner" {
		quotas, err = h.service.GetLineAccountQuotas(tenantID)
	} else {
		quotas, err = h.service.GetLineAccountQuotasByUserID(userID)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if quotas == nil {
		quotas = []*LineAccountQuota{}
	}

	return c.JSON(quotas)
}
