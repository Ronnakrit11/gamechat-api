package finance

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Type            string  `json:"type"`
		CategoryID      string  `json:"categoryId"`
		BankAccountID   string  `json:"bankAccountId"`
		ReferenceType   string  `json:"referenceType"`
		ReferenceID     string  `json:"referenceId"`
		Description     string  `json:"description"`
		Amount          float64 `json:"amount"`
		TransactionDate string  `json:"transactionDate"`
		PaymentMethod   string  `json:"paymentMethod"`
		ReceiptNumber   string  `json:"receiptNumber"`
		Notes           string  `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Type != "income" && req.Type != "expense" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "type must be 'income' or 'expense'"})
	}
	if req.Amount <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "amount must be greater than 0"})
	}

	if req.TransactionDate == "" {
		req.TransactionDate = time.Now().Format("2006-01-02")
	}

	createdBy := ""
	if name, ok := c.Locals("adminName").(string); ok && name != "" {
		createdBy = name
	}

	tx := &Transaction{
		TenantID:        tenantID,
		Type:            req.Type,
		CategoryID:      req.CategoryID,
		BankAccountID:   req.BankAccountID,
		ReferenceType:   req.ReferenceType,
		ReferenceID:     req.ReferenceID,
		Description:     req.Description,
		Amount:          req.Amount,
		TransactionDate: req.TransactionDate,
		PaymentMethod:   req.PaymentMethod,
		ReceiptNumber:   req.ReceiptNumber,
		Notes:           req.Notes,
		CreatedBy:       createdBy,
	}
	if err := h.service.Create(tx); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create transaction: " + err.Error()})
	}

	result, _ := h.service.GetByID(tenantID, tx.ID)
	if result != nil {
		return c.Status(fiber.StatusCreated).JSON(result)
	}
	return c.Status(fiber.StatusCreated).JSON(tx)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	txType := c.Query("type")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	categoryID := c.Query("categoryId")

	txs, err := h.service.List(tenantID, txType, startDate, endDate, categoryID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list transactions: " + err.Error()})
	}
	if txs == nil {
		txs = []*Transaction{}
	}
	return c.JSON(txs)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	tx, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Transaction not found"})
	}
	return c.JSON(tx)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	existing, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Transaction not found"})
	}

	var req struct {
		Type            string  `json:"type"`
		CategoryID      string  `json:"categoryId"`
		BankAccountID   string  `json:"bankAccountId"`
		ReferenceType   string  `json:"referenceType"`
		ReferenceID     string  `json:"referenceId"`
		Description     string  `json:"description"`
		Amount          float64 `json:"amount"`
		TransactionDate string  `json:"transactionDate"`
		PaymentMethod   string  `json:"paymentMethod"`
		ReceiptNumber   string  `json:"receiptNumber"`
		Notes           string  `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Type == "income" || req.Type == "expense" {
		existing.Type = req.Type
	}
	if req.CategoryID != "" {
		existing.CategoryID = req.CategoryID
	}
	if req.BankAccountID != "" {
		existing.BankAccountID = req.BankAccountID
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.Amount > 0 {
		existing.Amount = req.Amount
	}
	if req.TransactionDate != "" {
		existing.TransactionDate = req.TransactionDate
	}
	if req.PaymentMethod != "" {
		existing.PaymentMethod = req.PaymentMethod
	}
	if req.ReceiptNumber != "" {
		existing.ReceiptNumber = req.ReceiptNumber
	}
	existing.ReferenceType = req.ReferenceType
	existing.ReferenceID = req.ReferenceID
	existing.Notes = req.Notes

	if err := h.service.Update(existing); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update transaction: " + err.Error()})
	}

	result, _ := h.service.GetByID(tenantID, id)
	if result != nil {
		return c.JSON(result)
	}
	return c.JSON(existing)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete transaction: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) GetSummary(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	if startDate == "" {
		startDate = time.Now().Format("2006") + "-01-01"
	}
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}

	summary, err := h.service.GetSummary(tenantID, startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get summary: " + err.Error()})
	}
	return c.JSON(summary)
}

func (h *Handler) GetDashboard(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	stats, err := h.service.GetDashboardStats(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to get dashboard: " + err.Error()})
	}
	return c.JSON(stats)
}
