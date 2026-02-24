package sparoom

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

type CreateRequest struct {
	BranchID string `json:"branchId"`
	Name     string `json:"name"`
	RoomType string `json:"roomType"`
	Capacity int    `json:"capacity"`
	Status   string `json:"status"`
	Notes    string `json:"notes"`
	IsActive bool   `json:"isActive"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Room name is required"})
	}

	room := &SpaRoom{
		TenantID: tenantID,
		BranchID: req.BranchID,
		Name:     req.Name,
		RoomType: req.RoomType,
		Capacity: req.Capacity,
		Status:   req.Status,
		Notes:    req.Notes,
		IsActive: req.IsActive,
	}
	if room.RoomType == "" {
		room.RoomType = "single"
	}
	if room.Capacity == 0 {
		room.Capacity = 1
	}
	if room.Status == "" {
		room.Status = "available"
	}

	if err := h.service.Create(room); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create room: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(room)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	branchID := c.Query("branchId")
	rooms, err := h.service.ListByBranch(tenantID, branchID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch rooms: " + err.Error()})
	}
	if rooms == nil {
		rooms = []*SpaRoom{}
	}
	return c.JSON(rooms)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	room, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Room not found"})
	}
	return c.JSON(room)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	room, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Room not found"})
	}

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		room.Name = req.Name
	}
	if req.RoomType != "" {
		room.RoomType = req.RoomType
	}
	if req.Capacity > 0 {
		room.Capacity = req.Capacity
	}
	if req.Status != "" {
		room.Status = req.Status
	}
	room.Notes = req.Notes
	room.IsActive = req.IsActive
	room.BranchID = req.BranchID

	if err := h.service.Update(room); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update room: " + err.Error()})
	}
	return c.JSON(room)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete room: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}
