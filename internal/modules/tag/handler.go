package tag

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	tags, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if tags == nil {
		tags = []*Tag{}
	}

	return c.JSON(tags)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)

	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Name is required"})
	}

	tag, err := h.service.Create(tenantID, req.Name, req.Color)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(tag)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	id := c.Params("id")

	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	tag, err := h.service.Update(id, tenantID, req.Name, req.Color)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(tag)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	id := c.Params("id")

	if err := h.service.Delete(id, tenantID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) GetConversationTags(c *fiber.Ctx) error {
	conversationID := c.Params("id")

	tags, err := h.service.GetTagsByConversation(conversationID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if tags == nil {
		tags = []*Tag{}
	}

	return c.JSON(tags)
}

func (h *Handler) AddTagToConversation(c *fiber.Ctx) error {
	conversationID := c.Params("id")
	tagID := c.Params("tagId")

	if err := h.service.AddTagToConversation(conversationID, tagID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) RemoveTagFromConversation(c *fiber.Ctx) error {
	conversationID := c.Params("id")
	tagID := c.Params("tagId")

	if err := h.service.RemoveTagFromConversation(conversationID, tagID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
