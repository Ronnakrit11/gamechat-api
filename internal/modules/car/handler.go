package car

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
	brand := c.Query("brand")
	list, err := h.service.List(tenantID, status, brand)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if list == nil {
		list = []*Car{}
	}
	return c.JSON(list)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	car := &Car{}
	if err := c.BodyParser(car); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	car.TenantID = tenantID
	if car.Brand == "" || car.Model == "" {
		return c.Status(400).JSON(fiber.Map{"error": "brand and model are required"})
	}
	if err := h.service.Create(car); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(car)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	car, err := h.service.GetByID(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(car)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	car := &Car{}
	if err := c.BodyParser(car); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	car.TenantID = tenantID
	car.ID = c.Params("id")
	if err := h.service.Update(car); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(car)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.Delete(tenantID, c.Params("id")); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) UpdateStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var body struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	if err := h.service.UpdateStatus(tenantID, c.Params("id"), body.Status); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
