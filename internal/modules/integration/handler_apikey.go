package integration

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type APIKeyHandler struct {
	service *Service
}

func NewAPIKeyHandler(service *Service) *APIKeyHandler {
	return &APIKeyHandler{service: service}
}

type CreateAPIKeyRequest struct {
	KeyName string   `json:"keyName"`
	Scopes  []string `json:"scopes"`
}

// Create handles POST /api/integration/api-keys
// Returns the plaintext API key ONCE — it cannot be retrieved again.
func (h *APIKeyHandler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateAPIKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.KeyName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "keyName is required"})
	}

	key, plaintext, err := h.service.CreateAPIKey(tenantID, req.KeyName, req.Scopes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create API key: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":        key.ID,
		"keyName":   key.KeyName,
		"keyPrefix": key.KeyPrefix,
		"scopes":    key.Scopes,
		"apiKey":    plaintext,
		"message":   "Save this API key securely. It will not be shown again.",
	})
}

// List handles GET /api/integration/api-keys
func (h *APIKeyHandler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	keys, err := h.service.ListAPIKeys(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list API keys: " + err.Error()})
	}
	if keys == nil {
		keys = []*APIKey{}
	}
	return c.JSON(keys)
}

// Delete handles DELETE /api/integration/api-keys/:id
func (h *APIKeyHandler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.DeleteAPIKey(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete API key: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
