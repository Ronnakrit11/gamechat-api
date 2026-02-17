package wasender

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
	Name          string `json:"name"`
	APIKey        string `json:"apiKey"`
	WebhookSecret string `json:"webhookSecret"`
	SessionID     string `json:"sessionId"`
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

	if req.Name == "" || req.APIKey == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Name and API Key are required",
		})
	}

	account, err := h.service.Create(tenantID, req.Name, req.APIKey, req.WebhookSecret, req.SessionID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to create WaSender account",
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
			"message": "Failed to fetch WaSender accounts",
		})
	}

	if accounts == nil {
		accounts = []*WaSenderAccount{}
	}

	return c.JSON(accounts)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	account, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "WaSender account not found",
		})
	}

	return c.JSON(account)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to delete WaSender account",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

type UpdateRequest struct {
	Name          string `json:"name"`
	APIKey        string `json:"apiKey"`
	WebhookSecret string `json:"webhookSecret"`
	SessionID     string `json:"sessionId"`
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	var req UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	account, err := h.service.Update(id, req.Name, req.APIKey, req.WebhookSecret, req.SessionID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to update WaSender account",
		})
	}

	return c.JSON(account)
}

func (h *Handler) GetWebhookURL(c *fiber.Ctx) error {
	id := c.Params("id")

	// Get the base URL from request
	baseURL := c.BaseURL()
	webhookURL := baseURL + "/webhook/wasender/" + id

	return c.JSON(fiber.Map{
		"webhookUrl": webhookURL,
	})
}
