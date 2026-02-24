package examinationroom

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

type CreateExaminationRoomRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Floor       string `json:"floor"`
	IsActive    bool   `json:"isActive"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateExaminationRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Room name is required"})
	}

	room := &ExaminationRoom{
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		Floor:       req.Floor,
		IsActive:    req.IsActive,
	}

	if err := h.service.Create(room); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create examination room: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(room)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	rooms, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch examination rooms: " + err.Error()})
	}

	if rooms == nil {
		rooms = []*ExaminationRoom{}
	}

	return c.JSON(rooms)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	room, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Examination room not found"})
	}

	return c.JSON(room)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	room, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Examination room not found"})
	}

	var req CreateExaminationRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		room.Name = req.Name
	}
	room.Description = req.Description
	room.Floor = req.Floor
	room.IsActive = req.IsActive

	if err := h.service.Update(room); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update examination room: " + err.Error()})
	}

	return c.JSON(room)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete examination room: " + err.Error()})
	}

	return c.JSON(fiber.Map{"success": true})
}
