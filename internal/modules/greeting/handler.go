package greeting

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateRequest struct {
	ChannelType        string   `json:"channelType"`
	LineAccountID      string   `json:"lineAccountId"`
	FacebookPageID     string   `json:"facebookPageId"`
	WhatsappAccountID  string   `json:"whatsappAccountId"`
	WahaAccountID      string   `json:"wahaAccountId"`
	TelegramAccountID  string   `json:"telegramAccountId"`
	InstagramAccountID string   `json:"instagramAccountId"`
	MessageText        string   `json:"messageText"`
	ImageURL           string   `json:"imageUrl"`
	QuickReplies       []string `json:"quickReplies"`
	CooldownMinutes    int      `json:"cooldownMinutes"`
}

type UpdateRequest struct {
	ChannelType        string   `json:"channelType"`
	LineAccountID      string   `json:"lineAccountId"`
	FacebookPageID     string   `json:"facebookPageId"`
	WhatsappAccountID  string   `json:"whatsappAccountId"`
	WahaAccountID      string   `json:"wahaAccountId"`
	TelegramAccountID  string   `json:"telegramAccountId"`
	InstagramAccountID string   `json:"instagramAccountId"`
	MessageText        string   `json:"messageText"`
	ImageURL           string   `json:"imageUrl"`
	QuickReplies       []string `json:"quickReplies"`
	IsActive           *bool    `json:"isActive"`
	CooldownMinutes    *int     `json:"cooldownMinutes"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	items, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to list greeting messages"})
	}
	if items == nil {
		items = []*GreetingMessage{}
	}
	return c.JSON(items)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}

	if req.MessageText == "" {
		return c.Status(400).JSON(fiber.Map{"message": "messageText is required"})
	}
	if req.ChannelType == "" {
		req.ChannelType = "line"
	}
	if req.ChannelType == "line" && req.LineAccountID == "" {
		return c.Status(400).JSON(fiber.Map{"message": "lineAccountId is required for LINE channel"})
	}
	if req.ChannelType == "facebook" && req.FacebookPageID == "" {
		return c.Status(400).JSON(fiber.Map{"message": "facebookPageId is required for Facebook channel"})
	}
	if req.ChannelType == "whatsapp" && req.WhatsappAccountID == "" && req.WahaAccountID == "" {
		return c.Status(400).JSON(fiber.Map{"message": "whatsappAccountId or wahaAccountId is required for WhatsApp channel"})
	}
	if req.ChannelType == "telegram" && req.TelegramAccountID == "" {
		return c.Status(400).JSON(fiber.Map{"message": "telegramAccountId is required for Telegram channel"})
	}
	if req.ChannelType == "instagram" && req.InstagramAccountID == "" {
		return c.Status(400).JSON(fiber.Map{"message": "instagramAccountId is required for Instagram channel"})
	}

	g := &GreetingMessage{
		TenantID:           tenantID,
		ChannelType:        req.ChannelType,
		LineAccountID:      req.LineAccountID,
		FacebookPageID:     req.FacebookPageID,
		WhatsappAccountID:  req.WhatsappAccountID,
		WahaAccountID:      req.WahaAccountID,
		TelegramAccountID:  req.TelegramAccountID,
		InstagramAccountID: req.InstagramAccountID,
		MessageText:        req.MessageText,
		ImageURL:           req.ImageURL,
		QuickReplies:       QuickReplies(req.QuickReplies),
		IsActive:           true,
		CooldownMinutes:    req.CooldownMinutes,
	}

	created, err := h.service.Create(g)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to create greeting message", "error": err.Error()})
	}

	return c.Status(201).JSON(created)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	id := c.Params("id")

	var req UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}

	existing, err := h.service.Get(tenantID, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Greeting message not found"})
	}

	if req.ChannelType != "" {
		existing.ChannelType = req.ChannelType
	}
	if req.LineAccountID != "" {
		existing.LineAccountID = req.LineAccountID
	}
	if req.FacebookPageID != "" {
		existing.FacebookPageID = req.FacebookPageID
	}
	if req.WhatsappAccountID != "" {
		existing.WhatsappAccountID = req.WhatsappAccountID
	}
	if req.WahaAccountID != "" {
		existing.WahaAccountID = req.WahaAccountID
	}
	if req.TelegramAccountID != "" {
		existing.TelegramAccountID = req.TelegramAccountID
	}
	if req.InstagramAccountID != "" {
		existing.InstagramAccountID = req.InstagramAccountID
	}
	if req.MessageText != "" {
		existing.MessageText = req.MessageText
	}
	existing.ImageURL = req.ImageURL
	existing.QuickReplies = QuickReplies(req.QuickReplies)
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	if req.CooldownMinutes != nil {
		existing.CooldownMinutes = *req.CooldownMinutes
	}

	updated, err := h.service.Update(existing)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to update greeting message"})
	}

	return c.JSON(updated)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to delete greeting message"})
	}

	return c.SendStatus(204)
}

// Clone handler — clone greeting + all flow nodes
type CloneRequest struct {
	ChannelType        string `json:"channelType"`
	LineAccountID      string `json:"lineAccountId"`
	FacebookPageID     string `json:"facebookPageId"`
	WhatsappAccountID  string `json:"whatsappAccountId"`
	WahaAccountID      string `json:"wahaAccountId"`
	TelegramAccountID  string `json:"telegramAccountId"`
	InstagramAccountID string `json:"instagramAccountId"`
}

func (h *Handler) Clone(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	id := c.Params("id")

	var req CloneRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}

	cloned, err := h.service.Clone(tenantID, id, CloneTarget{
		ChannelType:        req.ChannelType,
		LineAccountID:      req.LineAccountID,
		FacebookPageID:     req.FacebookPageID,
		WhatsappAccountID:  req.WhatsappAccountID,
		WahaAccountID:      req.WahaAccountID,
		TelegramAccountID:  req.TelegramAccountID,
		InstagramAccountID: req.InstagramAccountID,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to clone", "error": err.Error()})
	}

	return c.Status(201).JSON(cloned)
}

// --- Flow Node Handlers ---

type CreateNodeRequest struct {
	ParentNodeID    *string      `json:"parentNodeId"`
	TriggerText     string       `json:"triggerText"`
	GoToNodeID      *string      `json:"goToNodeId"`
	CaptureResponse bool         `json:"captureResponse"`
	UseAiReply      bool         `json:"useAiReply"`
	NodeType        string       `json:"nodeType"`
	BookingType     string       `json:"bookingType"`
	MessageText     string       `json:"messageText"`
	ImageURL        string       `json:"imageUrl"`
	QuickReplies    []string     `json:"quickReplies"`
	ImagemapData    ImagemapData `json:"imagemapData"`
	SortOrder       int          `json:"sortOrder"`
}

type UpdateNodeRequest struct {
	ParentNodeID    *string      `json:"parentNodeId"`
	TriggerText     string       `json:"triggerText"`
	GoToNodeID      *string      `json:"goToNodeId"`
	CaptureResponse bool         `json:"captureResponse"`
	UseAiReply      bool         `json:"useAiReply"`
	NodeType        string       `json:"nodeType"`
	BookingType     string       `json:"bookingType"`
	MessageText     string       `json:"messageText"`
	ImageURL        string       `json:"imageUrl"`
	QuickReplies    []string     `json:"quickReplies"`
	ImagemapData    ImagemapData `json:"imagemapData"`
	SortOrder       int          `json:"sortOrder"`
}

func (h *Handler) ListNodes(c *fiber.Ctx) error {
	greetingID := c.Params("id")
	nodes, err := h.service.ListNodes(greetingID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to list nodes"})
	}
	if nodes == nil {
		nodes = []*FlowNode{}
	}
	return c.JSON(nodes)
}

func (h *Handler) CreateNode(c *fiber.Ctx) error {
	greetingID := c.Params("id")

	var req CreateNodeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}

	if req.NodeType == "" {
		req.NodeType = "text"
	}

	node := &FlowNode{
		GreetingID:      greetingID,
		ParentNodeID:    req.ParentNodeID,
		TriggerText:     req.TriggerText,
		GoToNodeID:      req.GoToNodeID,
		CaptureResponse: req.CaptureResponse,
		UseAiReply:      req.UseAiReply,
		NodeType:        req.NodeType,
		BookingType:     req.BookingType,
		MessageText:     req.MessageText,
		ImageURL:        req.ImageURL,
		QuickReplies:    QuickReplies(req.QuickReplies),
		ImagemapData:    req.ImagemapData,
		SortOrder:       req.SortOrder,
	}

	created, err := h.service.CreateNode(node)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to create node", "error": err.Error()})
	}

	return c.Status(201).JSON(created)
}

func (h *Handler) UpdateNode(c *fiber.Ctx) error {
	nodeID := c.Params("nodeId")

	var req UpdateNodeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}

	if req.NodeType == "" {
		req.NodeType = "text"
	}

	node := &FlowNode{
		ID:              nodeID,
		ParentNodeID:    req.ParentNodeID,
		TriggerText:     req.TriggerText,
		GoToNodeID:      req.GoToNodeID,
		CaptureResponse: req.CaptureResponse,
		UseAiReply:      req.UseAiReply,
		NodeType:        req.NodeType,
		BookingType:     req.BookingType,
		MessageText:     req.MessageText,
		ImageURL:        req.ImageURL,
		QuickReplies:    QuickReplies(req.QuickReplies),
		ImagemapData:    req.ImagemapData,
		SortOrder:       req.SortOrder,
	}

	updated, err := h.service.UpdateNode(node)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to update node"})
	}

	return c.JSON(updated)
}

func (h *Handler) DeleteNode(c *fiber.Ctx) error {
	nodeID := c.Params("nodeId")

	if err := h.service.DeleteNode(nodeID); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to delete node"})
	}

	return c.SendStatus(204)
}
