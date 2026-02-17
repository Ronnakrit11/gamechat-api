package document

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

type CreateDocumentRequest struct {
	DocumentType    DocumentType   `json:"documentType"`
	CustomerName    string         `json:"customerName"`
	CustomerAddress string         `json:"customerAddress"`
	CustomerPhone   string         `json:"customerPhone"`
	CustomerEmail   string         `json:"customerEmail"`
	Items           []DocumentItem `json:"items"`
	Subtotal        float64        `json:"subtotal"`
	VatRate         float64        `json:"vatRate"`
	VatAmount       float64        `json:"vatAmount"`
	Total           float64        `json:"total"`
	Notes           string         `json:"notes"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.DocumentType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Document type is required",
		})
	}

	if len(req.Items) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "At least one item is required",
		})
	}

	doc := &Document{
		TenantID:        tenantID,
		DocumentType:    req.DocumentType,
		CustomerName:    req.CustomerName,
		CustomerAddress: req.CustomerAddress,
		CustomerPhone:   req.CustomerPhone,
		CustomerEmail:   req.CustomerEmail,
		Items:           req.Items,
		Subtotal:        req.Subtotal,
		VatRate:         req.VatRate,
		VatAmount:       req.VatAmount,
		Total:           req.Total,
		Notes:           req.Notes,
	}

	if err := h.service.Create(doc); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to create document: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(doc)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	documents, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch documents: " + err.Error(),
		})
	}

	if documents == nil {
		documents = []*Document{}
	}

	return c.JSON(documents)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	doc, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Document not found",
		})
	}

	return c.JSON(doc)
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) UpdateStatus(c *fiber.Ctx) error {
	id := c.Params("id")

	var req UpdateStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if err := h.service.UpdateStatus(id, req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to update document status: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to delete document: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
