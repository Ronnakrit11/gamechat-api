package pkg

import (
	"github.com/ronnakrit/chat-api/internal/http/middleware"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(app *fiber.App, authMiddleware fiber.Handler) {
	packages := app.Group("/api/packages", authMiddleware)
	packages.Get("/", h.List)
	packages.Post("/", h.Create)
	packages.Get("/:id", h.Get)
	packages.Put("/:id", h.Update)
	packages.Delete("/:id", h.Delete)
}

type CreatePackageRequest struct {
	Name                 string `json:"name"`
	Description          string `json:"description"`
	DurationDays         int    `json:"durationDays"`
	MaxLineAccounts      int    `json:"maxLineAccounts"`
	MaxWhatsAppAccounts  int    `json:"maxWhatsappAccounts"`
	MaxFacebookPages     int    `json:"maxFacebookPages"`
	MaxTelegramAccounts  int    `json:"maxTelegramAccounts"`
	MaxInstagramAccounts int    `json:"maxInstagramAccounts"`
	IsActive             bool   `json:"isActive"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreatePackageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Package name is required",
		})
	}

	if req.DurationDays <= 0 {
		req.DurationDays = 30
	}

	pkg := &Package{
		TenantID:             tenantID,
		Name:                 req.Name,
		Description:          req.Description,
		DurationDays:         req.DurationDays,
		MaxLineAccounts:      req.MaxLineAccounts,
		MaxWhatsAppAccounts:  req.MaxWhatsAppAccounts,
		MaxFacebookPages:     req.MaxFacebookPages,
		MaxTelegramAccounts:  req.MaxTelegramAccounts,
		MaxInstagramAccounts: req.MaxInstagramAccounts,
		IsActive:             req.IsActive,
	}

	if err := h.service.Create(pkg); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to create package: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(pkg)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	packages, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch packages: " + err.Error(),
		})
	}

	if packages == nil {
		packages = []*Package{}
	}

	return c.JSON(packages)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	pkg, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Package not found",
		})
	}

	return c.JSON(pkg)
}

type UpdatePackageRequest struct {
	Name                 string `json:"name"`
	Description          string `json:"description"`
	DurationDays         int    `json:"durationDays"`
	MaxLineAccounts      int    `json:"maxLineAccounts"`
	MaxWhatsAppAccounts  int    `json:"maxWhatsappAccounts"`
	MaxFacebookPages     int    `json:"maxFacebookPages"`
	MaxTelegramAccounts  int    `json:"maxTelegramAccounts"`
	MaxInstagramAccounts int    `json:"maxInstagramAccounts"`
	IsActive             bool   `json:"isActive"`
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	pkg, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Package not found",
		})
	}

	var req UpdatePackageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name != "" {
		pkg.Name = req.Name
	}
	pkg.Description = req.Description
	if req.DurationDays > 0 {
		pkg.DurationDays = req.DurationDays
	}
	pkg.MaxLineAccounts = req.MaxLineAccounts
	pkg.MaxWhatsAppAccounts = req.MaxWhatsAppAccounts
	pkg.MaxFacebookPages = req.MaxFacebookPages
	pkg.MaxTelegramAccounts = req.MaxTelegramAccounts
	pkg.MaxInstagramAccounts = req.MaxInstagramAccounts
	pkg.IsActive = req.IsActive

	if err := h.service.Update(pkg); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to update package: " + err.Error(),
		})
	}

	return c.JSON(pkg)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to delete package: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
