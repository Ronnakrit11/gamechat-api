package spabooking

import (
	"log"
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

type CreateBookingRequest struct {
	BranchID       string `json:"branchId"`
	CustomerName   string `json:"customerName"`
	CustomerPhone  string `json:"customerPhone"`
	ConversationID string `json:"conversationId"`
	ServiceID      string `json:"serviceId"`
	TherapistID    string `json:"therapistId"`
	RoomID         string `json:"roomId"`
	Date           string `json:"date"`
	StartTime      string `json:"startTime"`
	EndTime        string `json:"endTime"`
	Notes          string `json:"notes"`
	IsWalkin       bool   `json:"isWalkin"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateBookingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Date == "" || req.StartTime == "" || req.EndTime == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Date, start time, and end time are required"})
	}

	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid start time format"})
	}
	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid end time format"})
	}

	b := &SpaBooking{
		TenantID:       tenantID,
		BranchID:       req.BranchID,
		CustomerName:   req.CustomerName,
		CustomerPhone:  req.CustomerPhone,
		ConversationID: req.ConversationID,
		ServiceID:      req.ServiceID,
		TherapistID:    req.TherapistID,
		RoomID:         req.RoomID,
		BookingDate:    req.Date,
		StartTime:      startTime,
		EndTime:        endTime,
		Status:         "booked",
		Notes:          req.Notes,
		IsWalkin:       req.IsWalkin,
	}

	if req.IsWalkin {
		b.Status = "arrived"
		// Use transactional method to atomically assign queue number and create booking
		if err := h.service.CreateWithQueueNumber(b); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": err.Error()})
		}
	} else {
		if err := h.service.Create(b); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": err.Error()})
		}
	}
	return c.Status(fiber.StatusCreated).JSON(b)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	date := c.Query("date")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	conversationID := c.Query("conversationId")

	if conversationID != "" {
		bookings, err := h.service.ListByConversation(tenantID, conversationID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch bookings: " + err.Error()})
		}
		if bookings == nil {
			bookings = []*SpaBooking{}
		}
		return c.JSON(bookings)
	}

	// Date range query (for calendar views)
	if startDate != "" && endDate != "" {
		bookings, err := h.service.ListByDateRange(tenantID, startDate, endDate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch bookings: " + err.Error()})
		}
		if bookings == nil {
			bookings = []*SpaBooking{}
		}
		return c.JSON(bookings)
	}

	branchID := c.Query("branchId")
	bookings, err := h.service.ListByDateAndBranch(tenantID, date, branchID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch bookings: " + err.Error()})
	}
	if bookings == nil {
		bookings = []*SpaBooking{}
	}
	return c.JSON(bookings)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	b, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Booking not found"})
	}
	return c.JSON(b)
}

func (h *Handler) UpdateStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	validStatuses := map[string]bool{
		"booked": true, "confirmed": true, "arrived": true,
		"in_service": true, "completed": true, "paid": true, "cancelled": true, "no_show": true,
	}
	if !validStatuses[req.Status] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid status"})
	}

	if err := h.service.UpdateStatus(tenantID, id, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update status: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

type UpdateBookingRequest struct {
	CustomerName   *string `json:"customerName"`
	CustomerPhone  *string `json:"customerPhone"`
	ConversationID *string `json:"conversationId"`
	ServiceID      *string `json:"serviceId"`
	TherapistID    *string `json:"therapistId"`
	RoomID         *string `json:"roomId"`
	Date           *string `json:"date"`
	StartTime      *string `json:"startTime"`
	EndTime        *string `json:"endTime"`
	Notes          *string `json:"notes"`
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	b, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Booking not found"})
	}

	var req UpdateBookingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.CustomerName != nil && *req.CustomerName != "" {
		b.CustomerName = *req.CustomerName
	}
	if req.CustomerPhone != nil {
		b.CustomerPhone = *req.CustomerPhone
	}
	if req.ServiceID != nil {
		b.ServiceID = *req.ServiceID
	}
	if req.TherapistID != nil {
		b.TherapistID = *req.TherapistID
	}
	if req.RoomID != nil {
		b.RoomID = *req.RoomID
	}
	if req.Date != nil && *req.Date != "" {
		b.BookingDate = *req.Date
	}
	if req.StartTime != nil && *req.StartTime != "" {
		if st, err := time.Parse(time.RFC3339, *req.StartTime); err == nil {
			b.StartTime = st
		}
	}
	if req.EndTime != nil && *req.EndTime != "" {
		if et, err := time.Parse(time.RFC3339, *req.EndTime); err == nil {
			b.EndTime = et
		}
	}
	if req.Notes != nil {
		b.Notes = *req.Notes
	}

	if err := h.service.Update(b); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update booking: " + err.Error()})
	}
	return c.JSON(b)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete booking: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) GetTodayStats(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	total, completed, waiting, err := h.service.GetTodayStats(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get stats: " + err.Error()})
	}
	return c.JSON(fiber.Map{"total": total, "completed": completed, "waiting": waiting})
}

func (h *Handler) GetDashboardStats(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	stats, err := h.service.GetDashboardStats(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get dashboard stats: " + err.Error()})
	}

	popular, popErr := h.service.GetPopularServices(tenantID)
	if popErr != nil {
		log.Printf("[SpaDashboard] GetPopularServices error: %v", popErr)
	}
	if popular == nil {
		popular = []PopularService{}
	}

	topTherapists, topErr := h.service.GetTopTherapists(tenantID)
	if topErr != nil {
		log.Printf("[SpaDashboard] GetTopTherapists error: %v", topErr)
	}
	if topTherapists == nil {
		topTherapists = []TopTherapist{}
	}

	return c.JSON(fiber.Map{
		"stats":           stats,
		"popularServices": popular,
		"topTherapists":   topTherapists,
	})
}
