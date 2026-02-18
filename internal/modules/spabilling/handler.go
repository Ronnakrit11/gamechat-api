package spabilling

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

type CreateBillingRequest struct {
	BookingID      string        `json:"bookingId"`
	CustomerName   string        `json:"customerName"`
	Subtotal       float64       `json:"subtotal"`
	DiscountAmount float64       `json:"discountAmount"`
	DiscountNote   string        `json:"discountNote"`
	VatRate        float64       `json:"vatRate"`
	PaymentMethod  string        `json:"paymentMethod"`
	Notes          string        `json:"notes"`
	Items          []ItemRequest `json:"items"`
}

type ItemRequest struct {
	Name      string  `json:"name"`
	Quantity  float64 `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateBillingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	b := &SpaBilling{
		TenantID:       tenantID,
		BookingID:      req.BookingID,
		CustomerName:   req.CustomerName,
		Subtotal:       req.Subtotal,
		DiscountAmount: req.DiscountAmount,
		DiscountNote:   req.DiscountNote,
		VatRate:        req.VatRate,
		PaymentMethod:  req.PaymentMethod,
		Notes:          req.Notes,
	}

	if err := h.service.Create(b); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create billing: " + err.Error()})
	}

	// Add items
	for _, item := range req.Items {
		bi := &BillingItem{
			BillingID: b.ID,
			Name:      item.Name,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		}
		h.service.AddItem(bi)
	}

	result, _ := h.service.GetByID(tenantID, b.ID)
	if result != nil {
		return c.Status(fiber.StatusCreated).JSON(result)
	}
	return c.Status(fiber.StatusCreated).JSON(b)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	billings, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch billings: " + err.Error()})
	}
	if billings == nil {
		billings = []*SpaBilling{}
	}
	return c.JSON(billings)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	b, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Billing not found"})
	}
	return c.JSON(b)
}

func (h *Handler) Pay(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		PaymentMethod string `json:"paymentMethod"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.PaymentMethod == "" {
		req.PaymentMethod = "cash"
	}

	if err := h.service.Pay(tenantID, id, req.PaymentMethod); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to process payment: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
