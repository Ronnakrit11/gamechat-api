package adminstats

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

func (h *Handler) GetAdminStats(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userRole := c.Locals("role").(string)

	// Only owner can access
	if userRole != "owner" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only owner can access admin stats",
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
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid start date format, use YYYY-MM-DD",
			})
		}
	} else {
		// Default to 30 days ago
		startDate = time.Now().AddDate(0, 0, -30)
	}

	if endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid end date format, use YYYY-MM-DD",
			})
		}
		// Set to end of day
		endDate = endDate.Add(24*time.Hour - time.Second)
	} else {
		// Default to now
		endDate = time.Now()
	}

	stats, err := h.service.GetAdminStats(tenantID, startDate, endDate)
	if err != nil {
		log.Printf("GetAdminStats error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get admin stats: " + err.Error(),
		})
	}

	if stats == nil {
		stats = []*AdminStat{}
	}

	return c.JSON(stats)
}

func (h *Handler) GetAdminDailyStats(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userRole := c.Locals("role").(string)

	// Only owner can access
	if userRole != "owner" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only owner can access admin stats",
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
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid start date format, use YYYY-MM-DD",
			})
		}
	} else {
		// Default to 7 days ago
		startDate = time.Now().AddDate(0, 0, -7)
	}

	if endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid end date format, use YYYY-MM-DD",
			})
		}
		// Set to end of day
		endDate = endDate.Add(24*time.Hour - time.Second)
	} else {
		// Default to now
		endDate = time.Now()
	}

	stats, err := h.service.GetAdminDailyStats(tenantID, startDate, endDate)
	if err != nil {
		log.Printf("GetAdminDailyStats error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get admin daily stats: " + err.Error(),
		})
	}

	if stats == nil {
		stats = []*AdminDailyStats{}
	}

	return c.JSON(stats)
}

func (h *Handler) GetAdminHourlyStats(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	userRole := c.Locals("role").(string)

	// Only owner can access
	if userRole != "owner" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only owner can access admin stats",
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
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid start date format, use YYYY-MM-DD",
			})
		}
	} else {
		// Default to 30 days ago
		startDate = time.Now().AddDate(0, 0, -30)
	}

	if endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid end date format, use YYYY-MM-DD",
			})
		}
		// Set to end of day
		endDate = endDate.Add(24*time.Hour - time.Second)
	} else {
		// Default to now
		endDate = time.Now()
	}

	stats, err := h.service.GetAdminHourlyStats(tenantID, startDate, endDate)
	if err != nil {
		log.Printf("GetAdminHourlyStats error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get admin hourly stats: " + err.Error(),
		})
	}

	if stats == nil {
		stats = []*AdminHourlyStats{}
	}

	return c.JSON(stats)
}
