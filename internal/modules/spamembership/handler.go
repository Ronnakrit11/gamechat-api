package spamembership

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

// ---- Membership Tier Handlers ----

func (h *Handler) CreateMembership(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Name            string  `json:"name"`
		Tier            string  `json:"tier"`
		DiscountPercent float64 `json:"discountPercent"`
		Description     string  `json:"description"`
		IsActive        bool    `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Name is required"})
	}

	m := &Membership{
		TenantID:        tenantID,
		Name:            req.Name,
		Tier:            req.Tier,
		DiscountPercent: req.DiscountPercent,
		Description:     req.Description,
		IsActive:        req.IsActive,
	}
	if m.Tier == "" {
		m.Tier = "normal"
	}

	if err := h.service.CreateMembership(m); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create membership: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(m)
}

func (h *Handler) ListMemberships(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	memberships, err := h.service.ListMemberships(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch memberships: " + err.Error()})
	}
	if memberships == nil {
		memberships = []*Membership{}
	}
	return c.JSON(memberships)
}

func (h *Handler) GetMembership(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	m, err := h.service.GetMembership(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Membership not found"})
	}
	return c.JSON(m)
}

func (h *Handler) UpdateMembership(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	m, err := h.service.GetMembership(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Membership not found"})
	}

	var req struct {
		Name            string  `json:"name"`
		Tier            string  `json:"tier"`
		DiscountPercent float64 `json:"discountPercent"`
		Description     string  `json:"description"`
		IsActive        bool    `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		m.Name = req.Name
	}
	if req.Tier != "" {
		m.Tier = req.Tier
	}
	m.DiscountPercent = req.DiscountPercent
	m.Description = req.Description
	m.IsActive = req.IsActive

	if err := h.service.UpdateMembership(m); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update membership: " + err.Error()})
	}
	return c.JSON(m)
}

func (h *Handler) DeleteMembership(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	if err := h.service.DeleteMembership(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete membership: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

// ---- Package Handlers ----

func (h *Handler) CreatePackage(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		CustomerName   string  `json:"customerName"`
		CustomerPhone  string  `json:"customerPhone"`
		ConversationID string  `json:"conversationId"`
		MembershipID   string  `json:"membershipId"`
		PackageName    string  `json:"packageName"`
		PackageType    string  `json:"packageType"`
		TotalCredits   float64 `json:"totalCredits"`
		TotalSessions  int     `json:"totalSessions"`
		Price          float64 `json:"price"`
		ExpiresAt      string  `json:"expiresAt"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.PackageName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Package name is required"})
	}

	p := &MemberPackage{
		TenantID:       tenantID,
		CustomerName:   req.CustomerName,
		CustomerPhone:  req.CustomerPhone,
		ConversationID: req.ConversationID,
		MembershipID:   req.MembershipID,
		PackageName:    req.PackageName,
		PackageType:    req.PackageType,
		TotalCredits:   req.TotalCredits,
		TotalSessions:  req.TotalSessions,
		Price:          req.Price,
	}
	if p.PackageType == "" {
		p.PackageType = "credits"
	}
	if req.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, req.ExpiresAt); err == nil {
			p.ExpiresAt = &t
		}
	}

	if err := h.service.CreatePackage(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create package: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) ListPackages(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	conversationID := c.Query("conversationId")

	var packages []*MemberPackage
	var err error
	if conversationID != "" {
		packages, err = h.service.ListPackagesByConversation(tenantID, conversationID)
	} else {
		packages, err = h.service.ListPackages(tenantID)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch packages: " + err.Error()})
	}
	if packages == nil {
		packages = []*MemberPackage{}
	}
	return c.JSON(packages)
}

func (h *Handler) GetPackage(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	p, err := h.service.GetPackage(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Package not found"})
	}
	return c.JSON(p)
}

func (h *Handler) UsePackage(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		Credits      float64 `json:"credits"`
		SessionsUsed int     `json:"sessionsUsed"`
		BookingID    string  `json:"bookingId"`
		Note         string  `json:"note"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if err := h.service.UsePackage(tenantID, id, req.Credits, req.SessionsUsed, req.BookingID, req.Note); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to use package: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) ListUsage(c *fiber.Ctx) error {
	id := c.Params("id")
	usages, err := h.service.ListUsage(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch usage: " + err.Error()})
	}
	if usages == nil {
		usages = []*PackageUsage{}
	}
	return c.JSON(usages)
}
