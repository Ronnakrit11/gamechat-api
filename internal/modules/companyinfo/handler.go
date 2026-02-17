package companyinfo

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

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	info, err := h.service.Get(tenantID)
	if err != nil {
		// Return empty info if not found
		return c.JSON(&CompanyInfo{TenantID: tenantID})
	}

	return c.JSON(info)
}

type SaveCompanyInfoRequest struct {
	CompanyName string `json:"companyName"`
	Address     string `json:"address"`
	TaxID       string `json:"taxId"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	LogoURL     string `json:"logoUrl"`
}

func (h *Handler) Save(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req SaveCompanyInfoRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	// Try to get existing
	existing, _ := h.service.Get(tenantID)

	info := &CompanyInfo{
		TenantID:    tenantID,
		CompanyName: req.CompanyName,
		Address:     req.Address,
		TaxID:       req.TaxID,
		Phone:       req.Phone,
		Email:       req.Email,
		LogoURL:     req.LogoURL,
	}

	if existing != nil {
		info.ID = existing.ID
		info.CreatedAt = existing.CreatedAt
	}

	if err := h.service.Upsert(info); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to save company info: " + err.Error(),
		})
	}

	return c.JSON(info)
}
