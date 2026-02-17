package waha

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

type CreateRequest struct {
	Name string `json:"name"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Name is required",
		})
	}

	// Get webhook base URL from request
	webhookBaseURL := c.BaseURL()

	account, err := h.service.Create(tenantID, req.Name, webhookBaseURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to create WhatsApp account: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(account)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	accounts, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch WhatsApp accounts",
		})
	}

	if accounts == nil {
		accounts = []*WAHAAccount{}
	}

	return c.JSON(accounts)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	account, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "WhatsApp account not found",
		})
	}

	return c.JSON(account)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to delete WhatsApp account",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) GetQRCode(c *fiber.Ctx) error {
	id := c.Params("id")

	qrCode, err := h.service.GetQRCode(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to get QR code: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"qrCode": qrCode,
	})
}

func (h *Handler) GetStatus(c *fiber.Ctx) error {
	id := c.Params("id")

	status, err := h.service.GetStatus(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to get status: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status": status,
	})
}
