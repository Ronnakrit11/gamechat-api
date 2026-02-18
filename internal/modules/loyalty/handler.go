package loyalty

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

// ==================== Tier Handlers ====================

func (h *Handler) ListTiers(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	tiers, err := h.service.ListTiers(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if tiers == nil {
		tiers = []*Tier{}
	}
	return c.JSON(tiers)
}

func (h *Handler) CreateTier(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	t := &Tier{}
	if err := c.BodyParser(t); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	t.TenantID = tenantID
	if err := h.service.CreateTier(t); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(t)
}

func (h *Handler) GetTier(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	t, err := h.service.GetTier(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(t)
}

func (h *Handler) UpdateTier(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	t := &Tier{}
	if err := c.BodyParser(t); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	t.TenantID = tenantID
	t.ID = c.Params("id")
	if err := h.service.UpdateTier(t); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(t)
}

func (h *Handler) DeleteTier(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteTier(tenantID, c.Params("id")); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Point Handlers ====================

func (h *Handler) EarnPoints(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var body struct {
		CustomerID    string `json:"customerId"`
		Points        int    `json:"points"`
		ReferenceType string `json:"referenceType"`
		ReferenceID   string `json:"referenceId"`
		Description   string `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil || body.CustomerID == "" || body.Points <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customerId and points > 0 required"})
	}
	createdBy := ""
	if adminName := c.Locals("adminName"); adminName != nil {
		createdBy = adminName.(string)
	}
	pt, err := h.service.EarnPoints(tenantID, body.CustomerID, body.Points, body.ReferenceType, body.ReferenceID, body.Description, createdBy)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(pt)
}

func (h *Handler) RedeemPoints(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var body struct {
		CustomerID  string `json:"customerId"`
		Points      int    `json:"points"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil || body.CustomerID == "" || body.Points <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customerId and points > 0 required"})
	}
	createdBy := ""
	if adminName := c.Locals("adminName"); adminName != nil {
		createdBy = adminName.(string)
	}
	pt, err := h.service.RedeemPoints(tenantID, body.CustomerID, body.Points, body.Description, createdBy)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(pt)
}

func (h *Handler) AdjustPoints(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var body struct {
		CustomerID  string `json:"customerId"`
		Points      int    `json:"points"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil || body.CustomerID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "customerId required"})
	}
	createdBy := ""
	if adminName := c.Locals("adminName"); adminName != nil {
		createdBy = adminName.(string)
	}
	pt, err := h.service.AdjustPoints(tenantID, body.CustomerID, body.Points, body.Description, createdBy)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(pt)
}

func (h *Handler) ListTransactions(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	customerID := c.Query("customerId")
	txType := c.Query("type")
	txs, err := h.service.ListTransactions(tenantID, customerID, txType)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if txs == nil {
		txs = []*PointTransaction{}
	}
	return c.JSON(txs)
}
