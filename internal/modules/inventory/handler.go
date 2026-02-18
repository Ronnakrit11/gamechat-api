package inventory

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

// ==================== Category Handlers ====================

func (h *Handler) ListCategories(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cats, err := h.service.ListCategories(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if cats == nil {
		cats = []*Category{}
	}
	return c.JSON(cats)
}

func (h *Handler) CreateCategory(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cat := &Category{}
	if err := c.BodyParser(cat); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	cat.TenantID = tenantID
	if err := h.service.CreateCategory(cat); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(cat)
}

func (h *Handler) GetCategory(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cat, err := h.service.GetCategory(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(cat)
}

func (h *Handler) UpdateCategory(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cat := &Category{}
	if err := c.BodyParser(cat); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	cat.TenantID = tenantID
	cat.ID = c.Params("id")
	if err := h.service.UpdateCategory(cat); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cat)
}

func (h *Handler) DeleteCategory(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteCategory(tenantID, c.Params("id")); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Item Handlers ====================

func (h *Handler) ListItems(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	categoryID := c.Query("categoryId")
	search := c.Query("search")
	lowStock := c.Query("lowStock") == "true"

	items, err := h.service.ListItems(tenantID, categoryID, search, lowStock)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if items == nil {
		items = []*Item{}
	}
	return c.JSON(items)
}

func (h *Handler) CreateItem(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	item := &Item{}
	if err := c.BodyParser(item); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	item.TenantID = tenantID
	if err := h.service.CreateItem(item); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(item)
}

func (h *Handler) GetItem(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	item, err := h.service.GetItem(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(item)
}

func (h *Handler) UpdateItem(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	item := &Item{}
	if err := c.BodyParser(item); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	item.TenantID = tenantID
	item.ID = c.Params("id")
	if err := h.service.UpdateItem(item); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(item)
}

func (h *Handler) DeleteItem(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteItem(tenantID, c.Params("id")); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) GetDashboard(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	stats, err := h.service.GetDashboard(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}
