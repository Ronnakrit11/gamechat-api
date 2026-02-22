package clinicservice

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

type CreateClinicServiceRequest struct {
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Category        string  `json:"category"`
	Price           float64 `json:"price"`
	DoctorFee       float64 `json:"doctorFee"`
	DoctorFeeType   string  `json:"doctorFeeType"`
	DurationMinutes int     `json:"durationMinutes"`
	IsActive        bool    `json:"isActive"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateClinicServiceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Service name is required"})
	}

	cs := &ClinicService{
		TenantID:        tenantID,
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		Price:           req.Price,
		DoctorFee:       req.DoctorFee,
		DoctorFeeType:   req.DoctorFeeType,
		DurationMinutes: req.DurationMinutes,
		IsActive:        req.IsActive,
	}

	if cs.DurationMinutes == 0 {
		cs.DurationMinutes = 30
	}

	if err := h.service.Create(cs); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create service: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(cs)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	services, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch services: " + err.Error()})
	}

	if services == nil {
		services = []*ClinicService{}
	}

	return c.JSON(services)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	cs, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Service not found"})
	}

	return c.JSON(cs)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	cs, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Service not found"})
	}

	var req CreateClinicServiceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		cs.Name = req.Name
	}
	cs.Description = req.Description
	cs.Category = req.Category
	cs.Price = req.Price
	cs.DoctorFee = req.DoctorFee
	cs.DoctorFeeType = req.DoctorFeeType
	cs.DurationMinutes = req.DurationMinutes
	cs.IsActive = req.IsActive

	if err := h.service.Update(cs); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update service: " + err.Error()})
	}

	return c.JSON(cs)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete service: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
