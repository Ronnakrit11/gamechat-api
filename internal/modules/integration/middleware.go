package integration

import (
	"database/sql"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// APIKeyAuth returns a Fiber middleware that authenticates requests using the X-API-Key header.
// It looks up the key by its prefix, verifies the full SHA-256 hash, checks scopes, and
// injects the tenant ID into c.Locals("tenantId").
func APIKeyAuth(repo *Repository, requiredScope string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			apiKey = c.Get("Authorization")
			apiKey = strings.TrimPrefix(apiKey, "Bearer ")
		}

		if apiKey == "" || len(apiKey) < 12 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Missing or invalid API key. Provide X-API-Key header.",
			})
		}

		prefix := apiKey[:12]
		keyRecord, err := repo.GetAPIKeyByPrefix(prefix)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error":   true,
					"message": "Invalid API key.",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   true,
				"message": "Failed to verify API key.",
			})
		}

		// Verify full hash
		if HashAPIKey(apiKey) != keyRecord.APIKeyHash {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Invalid API key.",
			})
		}

		// Check scope
		if requiredScope != "" && !hasScope(keyRecord.Scopes, requiredScope) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   true,
				"message": "API key does not have required scope: " + requiredScope,
			})
		}

		// Update last used (fire-and-forget)
		go func() { _ = repo.UpdateAPIKeyLastUsed(keyRecord.ID) }()

		// Inject tenant context
		c.Locals("tenantId", keyRecord.TenantID)
		c.Locals("apiKeyId", keyRecord.ID)
		c.Locals("apiKeyName", keyRecord.KeyName)

		return c.Next()
	}
}

func hasScope(scopes []string, required string) bool {
	for _, s := range scopes {
		if s == required || s == "*" {
			return true
		}
	}
	return false
}
