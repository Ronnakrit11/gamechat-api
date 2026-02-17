package performance

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetAdminPerformance(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only manager (sub-admin) can access this
	if userType != "admin" || role != "manager" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only managers can access performance data",
		})
	}

	// Parse date range from query params
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")

	var startDate, endDate time.Time
	var err error

	if startDateStr != "" {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			startDate = time.Now().AddDate(0, 0, -7) // Default to last 7 days
		}
	} else {
		startDate = time.Now().AddDate(0, 0, -7)
	}

	if endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			endDate = time.Now()
		}
		// Set to end of day
		endDate = endDate.Add(24*time.Hour - time.Second)
	} else {
		endDate = time.Now()
	}

	performance, err := h.service.GetAdminPerformance(tenantID, startDate, endDate)
	if err != nil {
		log.Printf("Performance error for tenant %s: %v", tenantID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get performance data: " + err.Error(),
		})
	}

	if performance == nil {
		performance = []*AdminPerformance{}
	}

	return c.JSON(performance)
}

func (h *Handler) GetSlowResponses(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only manager (sub-admin) can access this
	if userType != "admin" || role != "manager" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only managers can access performance data",
		})
	}

	// Parse date range from query params
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")

	var startDate, endDate time.Time
	var err error

	if startDateStr != "" {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			startDate = time.Now().AddDate(0, 0, -7)
		}
	} else {
		startDate = time.Now().AddDate(0, 0, -7)
	}

	if endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			endDate = time.Now()
		}
		endDate = endDate.Add(24*time.Hour - time.Second)
	} else {
		endDate = time.Now()
	}

	slowResponses, err := h.service.GetSlowResponses(tenantID, startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get slow responses: " + err.Error(),
		})
	}

	if slowResponses == nil {
		slowResponses = []*SlowResponse{}
	}

	return c.JSON(slowResponses)
}

func (h *Handler) GetPendingResponses(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only manager (sub-admin) can access this
	if userType != "admin" || role != "manager" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only managers can access performance data",
		})
	}

	pendingResponses, err := h.service.GetPendingResponses(tenantID)
	if err != nil {
		log.Printf("Pending responses error for tenant %s: %v", tenantID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get pending responses: " + err.Error(),
		})
	}

	if pendingResponses == nil {
		pendingResponses = []*SlowResponse{}
	}

	return c.JSON(pendingResponses)
}

type CreateWarningRequest struct {
	AdminID        string `json:"adminId"`
	ConversationID string `json:"conversationId"`
	WarningType    string `json:"warningType"`
}

func (h *Handler) CreateWarning(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only manager (sub-admin) can create warnings
	if userType != "admin" || role != "manager" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only managers can create warnings",
		})
	}

	var req CreateWarningRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.AdminID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "adminId is required",
		})
	}

	warningType := req.WarningType
	if warningType == "" {
		warningType = "slow_response"
	}

	if err := h.service.CreateWarning(req.AdminID, tenantID, req.ConversationID, warningType); err != nil {
		log.Printf("Failed to create warning: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create warning",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Warning created",
	})
}

func (h *Handler) GetSlowResponseHistory(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only manager can view history
	if userType != "admin" || role != "manager" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only managers can view slow response history",
		})
	}

	// Default to last 30 days
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	if start := c.Query("startDate"); start != "" {
		if t, err := time.Parse("2006-01-02", start); err == nil {
			startDate = t
		}
	}
	if end := c.Query("endDate"); end != "" {
		if t, err := time.Parse("2006-01-02", end); err == nil {
			endDate = t.Add(24*time.Hour - time.Second)
		}
	}

	limit := 100
	if l := c.QueryInt("limit", 100); l > 0 && l <= 500 {
		limit = l
	}

	history, err := h.service.GetSlowResponseHistory(tenantID, startDate, endDate, limit)
	if err != nil {
		log.Printf("Slow response history error for tenant %s: %v", tenantID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get slow response history",
		})
	}

	if history == nil {
		history = []*SlowResponseHistory{}
	}

	return c.JSON(history)
}

type LogSlowResponseRequest struct {
	AdminID             string  `json:"adminId"`
	ConversationID      string  `json:"conversationId"`
	CustomerName        string  `json:"customerName"`
	ChannelType         string  `json:"channelType"`
	CustomerMessageTime string  `json:"customerMessageTime"`
	AdminResponseTime   *string `json:"adminResponseTime"`
	ResponseTimeSeconds int     `json:"responseTimeSeconds"`
	WasWarned           bool    `json:"wasWarned"`
}

func (h *Handler) LogSlowResponse(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userType := c.Locals("userType")
	role := c.Locals("role")

	// Only manager can log slow responses
	if userType != "admin" || role != "manager" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only managers can log slow responses",
		})
	}

	var req LogSlowResponseRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.AdminID == "" || req.ResponseTimeSeconds == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "adminId and responseTimeSeconds are required",
		})
	}

	customerMsgTime, err := time.Parse(time.RFC3339, req.CustomerMessageTime)
	if err != nil {
		customerMsgTime = time.Now()
	}

	var adminResponseTime *time.Time
	if req.AdminResponseTime != nil && *req.AdminResponseTime != "" {
		if t, err := time.Parse(time.RFC3339, *req.AdminResponseTime); err == nil {
			adminResponseTime = &t
		}
	}

	if err := h.service.CreateSlowResponseHistory(
		req.AdminID,
		tenantID,
		req.ConversationID,
		req.CustomerName,
		req.ChannelType,
		customerMsgTime,
		adminResponseTime,
		req.ResponseTimeSeconds,
		req.WasWarned,
	); err != nil {
		log.Printf("Failed to log slow response: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to log slow response",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Slow response logged",
	})
}
