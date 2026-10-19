package payment

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/clinicledger"
	"time"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Create records money received from a customer (e.g. a transfer slip sent in chat).
// It writes both the payment (for daily settlement) and the ERP income entry, so
// every dashboard shows the same number.
func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		CustomerName  string  `json:"customerName"`
		Amount        float64 `json:"amount"`
		PaymentMethod string  `json:"paymentMethod"`
		BankAccountID string  `json:"bankAccountId"`
		Source        string  `json:"source"`
		Channel       string  `json:"channel"`
		SlipURL       string  `json:"slipUrl"`
		Notes         string  `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Amount <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "amount must be greater than 0"})
	}

	createdBy := ""
	if name, ok := c.Locals("adminName").(string); ok && name != "" {
		createdBy = name
	}

	desc := clinicledger.SourceCategory(req.Source)
	if req.CustomerName != "" {
		desc += " - " + req.CustomerName
	}
	if req.Notes != "" {
		desc += " (" + req.Notes + ")"
	}

	id, err := clinicledger.New(h.service.repo.db).RecordIncome(clinicledger.Income{
		TenantID:      tenantID,
		RefType:       "manual",
		RefID:         uuid.New().String(),
		Description:   desc,
		CustomerName:  req.CustomerName,
		Amount:        req.Amount,
		PaymentMethod: req.PaymentMethod,
		BankAccountID: req.BankAccountID,
		CreatedBy:     createdBy,
		Source:        req.Source,
		Channel:       req.Channel,
		SlipURL:       req.SlipURL,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create payment: " + err.Error()})
	}

	result, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	method := c.Query("method")

	payments, err := h.service.List(tenantID, startDate, endDate, method)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list payments: " + err.Error()})
	}
	if payments == nil {
		payments = []*Payment{}
	}
	return c.JSON(payments)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	p, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Payment not found"})
	}
	return c.JSON(p)
}

func (h *Handler) GetDailySettlement(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	date := c.Query("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	ds, err := h.service.GetDailySettlement(tenantID, date)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get settlement: " + err.Error()})
	}
	return c.JSON(ds)
}

func (h *Handler) CloseSettlement(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Date  string `json:"date"`
		Notes string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Date == "" {
		req.Date = time.Now().Format("2006-01-02")
	}

	closedBy := ""
	if name, ok := c.Locals("adminName").(string); ok && name != "" {
		closedBy = name
	}

	ds, err := h.service.CloseSettlement(tenantID, req.Date, closedBy, req.Notes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to close settlement: " + err.Error()})
	}
	return c.JSON(ds)
}
