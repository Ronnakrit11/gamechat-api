package stockmovement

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
	itemID := c.Query("itemId")
	movType := c.Query("type")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	movements, err := h.service.List(tenantID, itemID, movType, startDate, endDate)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if movements == nil {
		movements = []*Movement{}
	}
	return c.JSON(movements)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	m := &Movement{}
	if err := c.BodyParser(m); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	m.TenantID = tenantID
	if adminName := c.Locals("adminName"); adminName != nil {
		m.CreatedBy = adminName.(string)
	}
	if err := h.service.Create(m); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(m)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	m, err := h.service.Get(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(m)
}
