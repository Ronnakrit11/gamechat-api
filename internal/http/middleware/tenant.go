package middleware

import (
	"github.com/gofiber/fiber/v2"
)

func TenantRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tenantId := c.Locals("tenantId")
		if tenantId == nil || tenantId == "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   true,
				"message": "Tenant context required",
			})
		}
		return c.Next()
	}
}

func GetTenantID(c *fiber.Ctx) string {
	if tenantId := c.Locals("tenantId"); tenantId != nil {
		if id, ok := tenantId.(string); ok {
			return id
		}
	}
	return ""
}

func GetUserID(c *fiber.Ctx) string {
	if userId := c.Locals("userId"); userId != nil {
		if id, ok := userId.(string); ok {
			return id
		}
	}
	return ""
}
