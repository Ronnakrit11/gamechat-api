package therapist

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

type CreateTherapistRequest struct {
	BranchID    string   `json:"branchId"`
	Name        string   `json:"name"`
	Nickname    string   `json:"nickname"`
	Phone       string   `json:"phone"`
	Email       string   `json:"email"`
	AvatarURL   string   `json:"avatarUrl"`
	Specialties []string `json:"specialties"`
	IsActive    bool     `json:"isActive"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateTherapistRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Name is required"})
	}

	t := &Therapist{
		TenantID:    tenantID,
		BranchID:    req.BranchID,
		Name:        req.Name,
		Nickname:    req.Nickname,
		Phone:       req.Phone,
		Email:       req.Email,
		AvatarURL:   req.AvatarURL,
		Specialties: req.Specialties,
		IsActive:    req.IsActive,
	}
	if t.Specialties == nil {
		t.Specialties = []string{}
	}

	if err := h.service.Create(t); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create therapist: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(t)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	branchID := c.Query("branchId")
	therapists, err := h.service.ListByBranch(tenantID, branchID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch therapists: " + err.Error()})
	}
	if therapists == nil {
		therapists = []*Therapist{}
	}
	return c.JSON(therapists)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	t, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Therapist not found"})
	}
	return c.JSON(t)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	t, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Therapist not found"})
	}

	var req CreateTherapistRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		t.Name = req.Name
	}
	t.Nickname = req.Nickname
	t.Phone = req.Phone
	t.Email = req.Email
	t.AvatarURL = req.AvatarURL
	if req.Specialties != nil {
		t.Specialties = req.Specialties
	}
	t.IsActive = req.IsActive
	t.BranchID = req.BranchID

	if err := h.service.Update(t); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update therapist: " + err.Error()})
	}
	return c.JSON(t)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete therapist: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) GetSchedules(c *fiber.Ctx) error {
	therapistID := c.Params("id")
	schedules, err := h.service.GetSchedules(therapistID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch schedules: " + err.Error()})
	}
	if schedules == nil {
		schedules = []*TherapistSchedule{}
	}
	return c.JSON(schedules)
}

func (h *Handler) SetSchedule(c *fiber.Ctx) error {
	therapistID := c.Params("id")

	var req struct {
		DayOfWeek   int    `json:"dayOfWeek"`
		StartTime   string `json:"startTime"`
		EndTime     string `json:"endTime"`
		IsAvailable bool   `json:"isAvailable"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	s := &TherapistSchedule{
		TherapistID: therapistID,
		DayOfWeek:   req.DayOfWeek,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		IsAvailable: req.IsAvailable,
	}

	if err := h.service.SetSchedule(s); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to set schedule: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
