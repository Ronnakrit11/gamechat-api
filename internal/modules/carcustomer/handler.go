package carcustomer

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
	list, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if list == nil {
		list = []*CarCustomer{}
	}
	return c.JSON(list)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cust := &CarCustomer{}
	if err := c.BodyParser(cust); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	cust.TenantID = tenantID
	if cust.FirstName == "" {
		return c.Status(400).JSON(fiber.Map{"error": "firstName is required"})
	}
	if err := h.service.Create(cust); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(cust)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cust, err := h.service.GetByID(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(cust)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cust := &CarCustomer{}
	if err := c.BodyParser(cust); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	cust.TenantID = tenantID
	cust.ID = c.Params("id")
	if err := h.service.Update(cust); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cust)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.Delete(tenantID, c.Params("id")); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
