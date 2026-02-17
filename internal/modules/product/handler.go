package product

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

type CreateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Unit        string  `json:"unit"`
	IsActive    bool    `json:"isActive"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Product name is required",
		})
	}

	p := &Product{
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Unit:        req.Unit,
		IsActive:    req.IsActive,
	}

	if err := h.service.Create(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to create product: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	products, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch products: " + err.Error(),
		})
	}

	if products == nil {
		products = []*Product{}
	}

	return c.JSON(products)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	p, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Product not found",
		})
	}

	return c.JSON(p)
}

type UpdateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Unit        string  `json:"unit"`
	IsActive    bool    `json:"isActive"`
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	p, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Product not found",
		})
	}

	var req UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name != "" {
		p.Name = req.Name
	}
	p.Description = req.Description
	p.Price = req.Price
	p.Unit = req.Unit
	p.IsActive = req.IsActive

	if err := h.service.Update(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to update product: " + err.Error(),
		})
	}

	return c.JSON(p)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to delete product: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
