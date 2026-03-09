package http

import (
	"github.com/gofiber/fiber/v2"
)

// ErrorResponse sends a standardized JSON error response.
func ErrorResponse(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{
		"error":   true,
		"message": msg,
	})
}
