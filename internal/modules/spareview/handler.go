package spareview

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

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req struct {
		BookingID      string `json:"bookingId"`
		TherapistID    string `json:"therapistId"`
		ConversationID string `json:"conversationId"`
		CustomerName   string `json:"customerName"`
		Rating         int    `json:"rating"`
		Comment        string `json:"comment"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Rating < 1 || req.Rating > 5 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Rating must be between 1 and 5"})
	}

	rv := &SpaReview{
		TenantID:       tenantID,
		BookingID:      req.BookingID,
		TherapistID:    req.TherapistID,
		ConversationID: req.ConversationID,
		CustomerName:   req.CustomerName,
		Rating:         req.Rating,
		Comment:        req.Comment,
	}

	if err := h.service.Create(rv); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create review: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(rv)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	reviews, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch reviews: " + err.Error()})
	}
	if reviews == nil {
		reviews = []*SpaReview{}
	}
	return c.JSON(reviews)
}

func (h *Handler) GetStats(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	avg, count, err := h.service.GetAverageRating(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get stats: " + err.Error()})
	}
	return c.JSON(fiber.Map{"averageRating": avg, "totalReviews": count})
}
