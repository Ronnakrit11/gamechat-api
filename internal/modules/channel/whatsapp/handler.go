package whatsapp

import (
	"fmt"
	"log"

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
	Name              string `json:"name"`
	PhoneNumberID     string `json:"phoneNumberId"`
	BusinessAccountID string `json:"businessAccountId"`
	AccessToken       string `json:"accessToken"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)

	// Check package limit before creating
	currentCount, maxAllowed, err := h.service.CheckPackageLimit(userID)
	if err != nil {
		log.Printf("Error checking package limit: %v", err)
	} else if maxAllowed > 0 && currentCount >= maxAllowed {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": fmt.Sprintf("Package limit reached. Your package allows maximum %d WhatsApp account(s). Please upgrade your package.", maxAllowed),
		})
	}

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name == "" || req.PhoneNumberID == "" || req.BusinessAccountID == "" || req.AccessToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "All fields are required",
		})
	}

	account, err := h.service.Create(tenantID, userID, req.Name, req.PhoneNumberID, req.BusinessAccountID, req.AccessToken)
	if err != nil {
		log.Printf("WhatsApp: failed to create account: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to create WhatsApp account: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(account)
}

func (h *Handler) List(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	accounts, err := h.service.ListByUserID(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch WhatsApp accounts",
		})
	}

	if accounts == nil {
		accounts = []*WhatsAppAccount{}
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

type UpdateRequest struct {
	Name              string `json:"name"`
	PhoneNumberID     string `json:"phoneNumberId"`
	BusinessAccountID string `json:"businessAccountId"`
	AccessToken       string `json:"accessToken"`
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

	account, err := h.service.Update(id, req.Name, req.PhoneNumberID, req.BusinessAccountID, req.AccessToken)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to update WhatsApp account",
		})
	}

	return c.JSON(account)
}

func (h *Handler) GetWebhookURL(c *fiber.Ctx) error {
	id := c.Params("id")

	// Get the base URL from request
	baseURL := c.BaseURL()
	webhookURL := baseURL + "/webhook/whatsapp/" + id

	return c.JSON(fiber.Map{
		"webhookUrl": webhookURL,
	})
}
