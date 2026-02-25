package booking

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GET /api/google/auth-url
func (h *Handler) GetAuthURL(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	url := h.service.GetAuthURL(tenantID)
	return c.JSON(fiber.Map{"url": url})
}

// GET /api/google/callback (public - redirects to frontend)
func (h *Handler) OAuthCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	tenantID := c.Query("state")

	if code == "" || tenantID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "missing code or state"})
	}

	if err := h.service.ExchangeCode(c.Context(), code, tenantID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Redirect to frontend bookings page
	frontendURL := h.service.cfg.FrontendURL
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	return c.Redirect(frontendURL + "/bookings?google=connected")
}

// GET /api/google/status
func (h *Handler) GetConnectionStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	token, err := h.service.GetConnectionStatus(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if token == nil {
		return c.JSON(fiber.Map{"connected": false})
	}
	return c.JSON(fiber.Map{
		"connected":   true,
		"googleEmail": token.GoogleEmail,
		"connectedAt": token.CreatedAt,
	})
}

// DELETE /api/google/disconnect
func (h *Handler) Disconnect(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.Disconnect(tenantID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// GET /api/bookings
func (h *Handler) ListBookings(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	startStr := c.Query("start")
	endStr := c.Query("end")

	var startTime, endTime time.Time
	var err error

	if startStr != "" {
		startTime, err = time.Parse(time.RFC3339, startStr)
		if err != nil {
			startTime, err = time.Parse("2006-01-02", startStr)
			if err != nil {
				return c.Status(400).JSON(fiber.Map{"error": "invalid start date"})
			}
		}
	} else {
		// Default: current month
		now := time.Now()
		startTime = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	if endStr != "" {
		endTime, err = time.Parse(time.RFC3339, endStr)
		if err != nil {
			endTime, err = time.Parse("2006-01-02", endStr)
			if err != nil {
				return c.Status(400).JSON(fiber.Map{"error": "invalid end date"})
			}
		}
	} else {
		endTime = startTime.AddDate(0, 1, 0)
	}

	bookings, err := h.service.ListBookings(tenantID, startTime, endTime)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if bookings == nil {
		bookings = []Booking{}
	}
	return c.JSON(fiber.Map{"bookings": bookings})
}

// POST /api/bookings
func (h *Handler) CreateBooking(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req struct {
		Title          string `json:"title"`
		Description    string `json:"description"`
		CustomerName   string `json:"customerName"`
		CustomerPhone  string `json:"customerPhone"`
		StartTime      string `json:"startTime"`
		EndTime        string `json:"endTime"`
		ChannelType    string `json:"channelType"`
		ChannelName    string `json:"channelName"`
		ConversationID string `json:"conversationId"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Title == "" || req.StartTime == "" || req.EndTime == "" {
		return c.Status(400).JSON(fiber.Map{"error": "title, startTime, and endTime are required"})
	}

	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid startTime format"})
	}
	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid endTime format"})
	}

	booking := &Booking{
		Title:          req.Title,
		Description:    req.Description,
		CustomerName:   req.CustomerName,
		CustomerPhone:  req.CustomerPhone,
		StartTime:      startTime,
		EndTime:        endTime,
		ChannelType:    req.ChannelType,
		ChannelName:    req.ChannelName,
		ConversationID: req.ConversationID,
	}

	if err := h.service.CreateBooking(tenantID, booking); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(booking)
}

// GET /api/bookings/:id
func (h *Handler) GetBooking(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	booking, err := h.service.GetBooking(tenantID, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if booking == nil {
		return c.Status(404).JSON(fiber.Map{"error": "booking not found"})
	}
	return c.JSON(booking)
}

// PUT /api/bookings/:id/cancel
func (h *Handler) CancelBooking(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.CancelBooking(tenantID, id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// GET /api/bookings/calendar-events
func (h *Handler) GetCalendarEvents(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr == "" || endStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "start and end are required"})
	}

	startTime, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		startTime, err = time.Parse("2006-01-02", startStr)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid start date"})
		}
	}
	endTime, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		endTime, err = time.Parse("2006-01-02", endStr)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid end date"})
		}
	}

	events, err := h.service.GetCalendarEvents(tenantID, startTime, endTime)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if events == nil {
		events = []CalendarEvent{}
	}
	return c.JSON(fiber.Map{"events": events})
}

// GET /api/public/free-slots?tenantId=xxx&date=2026-03-01 (no auth)
func (h *Handler) GetPublicFreeSlots(c *fiber.Ctx) error {
	tenantID := c.Query("tenantId")
	if tenantID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "tenantId is required"})
	}

	dateStr := c.Query("date")
	if dateStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "date is required"})
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid date format (use YYYY-MM-DD)"})
	}

	slots, err := h.service.GetFreeSlots(tenantID, date)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if slots == nil {
		slots = []FreeSlot{}
	}
	return c.JSON(fiber.Map{"slots": slots})
}

// GET /api/bookings/free-slots
func (h *Handler) GetFreeSlots(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	dateStr := c.Query("date")
	if dateStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "date is required"})
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid date format (use YYYY-MM-DD)"})
	}

	slots, err := h.service.GetFreeSlots(tenantID, date)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if slots == nil {
		slots = []FreeSlot{}
	}
	return c.JSON(fiber.Map{"slots": slots})
}
