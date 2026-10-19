package admin

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateRequest struct {
	Email        string   `json:"email"`
	Password     string   `json:"password"`
	Name         string   `json:"name"`
	Role         string   `json:"role"`
	WorkShiftID  *string  `json:"workShiftId"`
	AllowedMenus []string `json:"allowedMenus"`
	DoctorID     *string  `json:"doctorId"`
}

type UpdateRequest struct {
	Email        string   `json:"email"`
	Name         string   `json:"name"`
	Role         string   `json:"role"`
	Status       string   `json:"status"`
	WorkShiftID  *string  `json:"workShiftId"`
	AllowedMenus []string `json:"allowedMenus"`
	DoctorID     *string  `json:"doctorId"`
}

type UpdatePasswordRequest struct {
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type VerifyOTPRequest struct {
	AdminID string `json:"adminId"`
	OTPCode string `json:"otpCode"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Email == "" || req.Password == "" || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email, password, and name are required",
		})
	}

	if req.Role == "" {
		req.Role = "admin"
	}

	admin, err := h.service.Create(tenantID, req.Email, req.Password, req.Name, req.Role, req.WorkShiftID, req.AllowedMenus, req.DoctorID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(admin)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	admins, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to list admins",
		})
	}

	if admins == nil {
		admins = []*Admin{}
	}

	return c.JSON(admins)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	admin, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Admin not found",
		})
	}

	return c.JSON(admin)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	var req UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	admin, err := h.service.Update(id, req.Email, req.Name, req.Role, req.Status, req.WorkShiftID, req.AllowedMenus, req.DoctorID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(admin)
}

func (h *Handler) UpdatePassword(c *fiber.Ctx) error {
	id := c.Params("id")

	var req UpdatePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Password is required",
		})
	}

	if err := h.service.UpdatePassword(id, req.Password); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

type ChannelAssignmentRequest struct {
	ChannelType string `json:"channelType"`
	ChannelID   string `json:"channelId"`
}

func (h *Handler) GetChannelAssignments(c *fiber.Ctx) error {
	id := c.Params("id")

	assignments, err := h.service.GetChannelAssignments(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get channel assignments",
		})
	}

	if assignments == nil {
		assignments = []ChannelAssignment{}
	}

	return c.JSON(assignments)
}

func (h *Handler) SetChannelAssignments(c *fiber.Ctx) error {
	id := c.Params("id")

	var req []ChannelAssignmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	assignments := make([]ChannelAssignment, len(req))
	for i, r := range req {
		assignments[i] = ChannelAssignment{
			AdminID:     id,
			ChannelType: r.ChannelType,
			ChannelID:   r.ChannelID,
		}
	}

	if err := h.service.SetChannelAssignments(id, assignments); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to set channel assignments",
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Email and password are required",
		})
	}

	admin, token, requireOTP, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	// If OTP is required, return admin info without token
	if requireOTP {
		return c.JSON(fiber.Map{
			"requireOTP": true,
			"adminId":    admin.ID,
			"adminName":  admin.Name,
			"message":    "OTP has been sent to Telegram group",
		})
	}

	return c.JSON(fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":    admin.ID,
			"email": admin.Email,
			"name":  admin.Name,
			"role":  admin.Role,
		},
	})
}

func (h *Handler) VerifyOTP(c *fiber.Ctx) error {
	var req VerifyOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.AdminID == "" || req.OTPCode == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Admin ID and OTP code are required",
		})
	}

	admin, token, err := h.service.VerifyOTP(req.AdminID, req.OTPCode)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":    admin.ID,
			"email": admin.Email,
			"name":  admin.Name,
			"role":  admin.Role,
		},
	})
}
