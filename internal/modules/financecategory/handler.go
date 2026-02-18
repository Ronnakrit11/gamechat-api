package financecategory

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

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Color    string `json:"color"`
		Icon     string `json:"icon"`
		IsActive *bool  `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" || (req.Type != "income" && req.Type != "expense") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "name and type (income/expense) are required"})
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	cat := &FinanceCategory{
		TenantID: tenantID,
		Name:     req.Name,
		Type:     req.Type,
		Color:    req.Color,
		Icon:     req.Icon,
		IsActive: isActive,
	}
	if err := h.service.Create(cat); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create category: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(cat)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	catType := c.Query("type")
	cats, err := h.service.List(tenantID, catType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list categories: " + err.Error()})
	}
	if cats == nil {
		cats = []*FinanceCategory{}
	}
	return c.JSON(cats)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	cat, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Category not found"})
	}
	return c.JSON(cat)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	existing, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Category not found"})
	}

	var req struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Color    string `json:"color"`
		Icon     string `json:"icon"`
		IsActive *bool  `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Type == "income" || req.Type == "expense" {
		existing.Type = req.Type
	}
	if req.Color != "" {
		existing.Color = req.Color
	}
	if req.Icon != "" {
		existing.Icon = req.Icon
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	if err := h.service.Update(existing); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update category: " + err.Error()})
	}
	return c.JSON(existing)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete category: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
