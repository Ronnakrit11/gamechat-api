package bankaccount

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

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Name          string  `json:"name"`
		BankName      string  `json:"bankName"`
		AccountNumber string  `json:"accountNumber"`
		AccountType   string  `json:"accountType"`
		Balance       float64 `json:"balance"`
		IsDefault     *bool   `json:"isDefault"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "name is required"})
	}

	isDefault := false
	if req.IsDefault != nil {
		isDefault = *req.IsDefault
	}

	ba := &BankAccount{
		TenantID:      tenantID,
		Name:          req.Name,
		BankName:      req.BankName,
		AccountNumber: req.AccountNumber,
		AccountType:   req.AccountType,
		Balance:       req.Balance,
		IsDefault:     isDefault,
		IsActive:      true,
	}
	if err := h.service.Create(ba); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create bank account: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(ba)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	accounts, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list bank accounts: " + err.Error()})
	}
	if accounts == nil {
		accounts = []*BankAccount{}
	}
	return c.JSON(accounts)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	ba, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Bank account not found"})
	}
	return c.JSON(ba)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	existing, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Bank account not found"})
	}

	var req struct {
		Name          string  `json:"name"`
		BankName      string  `json:"bankName"`
		AccountNumber string  `json:"accountNumber"`
		AccountType   string  `json:"accountType"`
		Balance       *float64 `json:"balance"`
		IsDefault     *bool   `json:"isDefault"`
		IsActive      *bool   `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.BankName != "" {
		existing.BankName = req.BankName
	}
	if req.AccountNumber != "" {
		existing.AccountNumber = req.AccountNumber
	}
	if req.AccountType != "" {
		existing.AccountType = req.AccountType
	}
	if req.Balance != nil {
		existing.Balance = *req.Balance
	}
	if req.IsDefault != nil {
		existing.IsDefault = *req.IsDefault
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	if err := h.service.Update(existing); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update bank account: " + err.Error()})
	}
	return c.JSON(existing)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete bank account: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
