package doctor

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

type CreateDoctorRequest struct {
	Name          string `json:"name"`
	LicenseNumber string `json:"licenseNumber"`
	Specialty     string `json:"specialty"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	AvatarURL     string `json:"avatarUrl"`
	IsActive      bool   `json:"isActive"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateDoctorRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Doctor name is required"})
	}

	d := &Doctor{
		TenantID:      tenantID,
		Name:          req.Name,
		LicenseNumber: req.LicenseNumber,
		Specialty:     req.Specialty,
		Phone:         req.Phone,
		Email:         req.Email,
		AvatarURL:     req.AvatarURL,
		IsActive:      req.IsActive,
	}

	if err := h.service.Create(d); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create doctor: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(d)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	doctors, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch doctors: " + err.Error()})
	}

	if doctors == nil {
		doctors = []*Doctor{}
	}

	return c.JSON(doctors)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	d, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Doctor not found"})
	}

	return c.JSON(d)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	d, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Doctor not found"})
	}

	var req CreateDoctorRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		d.Name = req.Name
	}
	d.LicenseNumber = req.LicenseNumber
	d.Specialty = req.Specialty
	d.Phone = req.Phone
	d.Email = req.Email
	d.AvatarURL = req.AvatarURL
	d.IsActive = req.IsActive

	if err := h.service.Update(d); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update doctor: " + err.Error()})
	}

	return c.JSON(d)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete doctor: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
