package carbooking

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ==================== Booking Handlers ====================

func (h *Handler) ListBookings(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	list, err := h.service.ListBookings(tenantID, c.Query("status"))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if list == nil {
		list = []*CarBooking{}
	}
	return c.JSON(list)
}

func (h *Handler) CreateBooking(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	b := &CarBooking{}
	if err := c.BodyParser(b); err != nil {
		log.Printf("[CarBooking] BodyParser error: %v, body: %s", err, string(c.Body()))
		return c.Status(400).JSON(fiber.Map{"error": "invalid request: " + err.Error()})
	}
	b.TenantID = tenantID
	if b.CarID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "carId is required"})
	}
	if err := h.service.CreateBooking(b); err != nil {
		log.Printf("[CarBooking] CreateBooking error: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(b)
}

func (h *Handler) GetBooking(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	b, err := h.service.GetBooking(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(b)
}

func (h *Handler) UpdateBookingStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var body struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	if err := h.service.UpdateBookingStatus(tenantID, c.Params("id"), body.Status); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Service Job Handlers ====================

func (h *Handler) ListJobs(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	list, err := h.service.ListJobs(tenantID, c.Query("status"), c.Query("jobType"))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if list == nil {
		list = []*ServiceJob{}
	}
	return c.JSON(list)
}

func (h *Handler) CreateJob(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	j := &ServiceJob{}
	if err := c.BodyParser(j); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	j.TenantID = tenantID
	if j.Title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "title is required"})
	}
	if err := h.service.CreateJob(j); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(j)
}

func (h *Handler) GetJob(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	j, err := h.service.GetJob(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(j)
}

func (h *Handler) UpdateJobStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var body struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	createdBy := ""
	if adminName := c.Locals("adminName"); adminName != nil {
		createdBy = adminName.(string)
	}
	if err := h.service.UpdateJobStatus(tenantID, c.Params("id"), body.Status, body.Note, createdBy); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) AddJobItem(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	item := &ServiceJobItem{}
	if err := c.BodyParser(item); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	item.JobID = c.Params("id")
	if err := h.service.AddJobItem(tenantID, item); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(item)
}

func (h *Handler) DeleteJobItem(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Params("id")
	itemID := c.Params("itemId")
	if err := h.service.DeleteJobItem(tenantID, jobID, itemID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Dashboard ====================

func (h *Handler) GetDashboard(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	d, err := h.service.GetDashboard(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(d)
}
