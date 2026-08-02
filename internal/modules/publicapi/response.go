package publicapi

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Meta struct {
	Total     int    `json:"total,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Offset    int    `json:"offset,omitempty"`
	RequestID string `json:"requestId"`
}

type APIResponse struct {
	Data  interface{} `json:"data"`
	Meta  *Meta       `json:"meta,omitempty"`
	Error interface{} `json:"error"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func newRequestID() string {
	return "req_" + uuid.New().String()[:8]
}

func respondOK(c *fiber.Ctx, data interface{}) error {
	return c.JSON(APIResponse{
		Data:  data,
		Meta:  &Meta{RequestID: newRequestID()},
		Error: nil,
	})
}

func respondList(c *fiber.Ctx, data interface{}, total, limit, offset int) error {
	return c.JSON(APIResponse{
		Data: data,
		Meta: &Meta{
			Total:     total,
			Limit:     limit,
			Offset:    offset,
			RequestID: newRequestID(),
		},
		Error: nil,
	})
}

func respondCreated(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(APIResponse{
		Data:  data,
		Meta:  &Meta{RequestID: newRequestID()},
		Error: nil,
	})
}

func respondDeleted(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func respondError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(APIResponse{
		Data:  nil,
		Error: APIError{Code: code, Message: message},
	})
}

func respondBadRequest(c *fiber.Ctx, message string) error {
	return respondError(c, fiber.StatusBadRequest, "BAD_REQUEST", message)
}

func respondNotFound(c *fiber.Ctx, message string) error {
	return respondError(c, fiber.StatusNotFound, "NOT_FOUND", message)
}

func respondServerError(c *fiber.Ctx, message string) error {
	return respondError(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", message)
}

func respondForbidden(c *fiber.Ctx, message string) error {
	return respondError(c, fiber.StatusForbidden, "FORBIDDEN", message)
}

// getPagination extracts limit and offset from query params with defaults.
func getPagination(c *fiber.Ctx) (limit, offset int) {
	limit = c.QueryInt("limit", 50)
	offset = c.QueryInt("offset", 0)
	if limit < 1 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// getTenantID extracts tenant ID from Fiber locals (set by API key middleware).
func getTenantID(c *fiber.Ctx) string {
	tid, _ := c.Locals("tenantId").(string)
	return tid
}
