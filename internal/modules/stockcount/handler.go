package stockcount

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
	status := c.Query("status")
	counts, err := h.service.List(tenantID, status)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if counts == nil {
		counts = []*StockCount{}
	}
	return c.JSON(counts)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	sc := &StockCount{}
	if err := c.BodyParser(sc); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	sc.TenantID = tenantID
	if adminName := c.Locals("adminName"); adminName != nil {
		sc.CreatedBy = adminName.(string)
	}
	if err := h.service.Create(sc); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(sc)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	sc, err := h.service.Get(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(sc)
}

func (h *Handler) Complete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	completedBy := ""
	if adminName := c.Locals("adminName"); adminName != nil {
		completedBy = adminName.(string)
	}
	if err := h.service.Complete(tenantID, c.Params("id"), completedBy); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
