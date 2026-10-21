package coursebundle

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

// ==================== Bundle Handlers ====================

func (h *Handler) ListBundles(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	bundles, err := h.service.ListBundles(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if bundles == nil {
		bundles = []*CourseBundle{}
	}
	return c.JSON(bundles)
}

func (h *Handler) CreateBundle(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	b := &CourseBundle{}
	if err := c.BodyParser(b); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	b.TenantID = tenantID
	if b.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "name is required"})
	}
	if err := h.service.CreateBundle(b); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(b)
}

func (h *Handler) GetBundle(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	b, err := h.service.GetBundle(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(b)
}

func (h *Handler) UpdateBundle(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	b := &CourseBundle{}
	if err := c.BodyParser(b); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	b.TenantID = tenantID
	b.ID = c.Params("id")
	if err := h.service.UpdateBundle(b); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(b)
}

// SetBundleActive toggles whether a course is open for sale.
func (h *Handler) SetBundleActive(c *fiber.Ctx) error {
	var body struct {
		IsActive bool `json:"isActive"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	if err := h.service.SetBundleActive(middleware.GetTenantID(c), c.Params("id"), body.IsActive); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "isActive": body.IsActive})
}

func (h *Handler) DeleteBundle(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteBundle(tenantID, c.Params("id")); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Purchase Handlers ====================

func (h *Handler) ListPurchases(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")
	status := c.Query("status")
	purchases, err := h.service.ListPurchases(tenantID, patientID, status)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if purchases == nil {
		purchases = []*CoursePurchase{}
	}
	return c.JSON(purchases)
}

func (h *Handler) CreatePurchase(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	p := &CoursePurchase{}
	if err := c.BodyParser(p); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	p.TenantID = tenantID
	if adminName := c.Locals("adminName"); adminName != nil {
		p.CreatedBy = adminName.(string)
	}
	if p.BundleID == "" || p.PatientID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "bundleId and patientId are required"})
	}
	if err := h.service.CreatePurchase(p); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(p)
}

func (h *Handler) GetPurchase(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	p, err := h.service.GetPurchase(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(p)
}

// ==================== Use Course ====================

func (h *Handler) UseCourse(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	purchaseID := c.Params("id")

	var body struct {
		BundleItemID string `json:"bundleItemId"`
		DoctorID     string `json:"doctorId"`
		Notes        string `json:"notes"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	if body.BundleItemID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "bundleItemId is required"})
	}

	createdBy := ""
	if adminName := c.Locals("adminName"); adminName != nil {
		createdBy = adminName.(string)
	}

	log, err := h.service.UseCourse(tenantID, purchaseID, body.BundleItemID, body.DoctorID, body.Notes, createdBy)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(log)
}

// ==================== Usage Logs ====================

func (h *Handler) ListUsageLogs(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	purchaseID := c.Query("purchaseId")
	doctorID := c.Query("doctorId")
	if scopedID, scoped := middleware.ScopedDoctor(c); scoped {
		if scopedID == "" {
			return c.JSON([]*CourseUsageLog{})
		}
		doctorID = scopedID // a doctor login only ever sees its own sessions
	}
	logs, err := h.service.ListUsageLogs(tenantID, purchaseID, doctorID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if logs == nil {
		logs = []*CourseUsageLog{}
	}
	return c.JSON(logs)
}

// ==================== Doctor Fee Summary ====================

func (h *Handler) GetDoctorFeeSummary(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	doctorID := c.Query("doctorId")
	dateFrom := c.Query("dateFrom")
	dateTo := c.Query("dateTo")
	if scopedID, scoped := middleware.ScopedDoctor(c); scoped {
		if scopedID == "" {
			return c.JSON([]*DoctorFeeSummary{})
		}
		doctorID = scopedID // a doctor login only ever sees its own fees
	}
	summaries, err := h.service.GetDoctorFeeSummary(tenantID, doctorID, dateFrom, dateTo)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if summaries == nil {
		summaries = []*DoctorFeeSummary{}
	}
	return c.JSON(summaries)
}

// PayDoctorFees settles all pending fees of one doctor for a period.
func (h *Handler) PayDoctorFees(c *fiber.Ctx) error {
	if _, scoped := middleware.ScopedDoctor(c); scoped {
		return c.Status(403).JSON(fiber.Map{"error": "doctors cannot pay out doctor fees"})
	}
	tenantID := middleware.GetTenantID(c)
	var body struct {
		DoctorID string `json:"doctorId"`
		DateFrom string `json:"dateFrom"`
		DateTo   string `json:"dateTo"`
	}
	if err := c.BodyParser(&body); err != nil || body.DoctorID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "doctorId is required"})
	}
	paidBy := ""
	if adminName := c.Locals("adminName"); adminName != nil {
		paidBy = adminName.(string)
	}
	total, err := h.service.PayDoctorFees(tenantID, body.DoctorID, body.DateFrom, body.DateTo, paidBy)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "paid": total})
}

// ListDoctorFeeDetails is the detail behind GetDoctorFeeSummary.
func (h *Handler) ListDoctorFeeDetails(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	doctorID := c.Query("doctorId")
	if scopedID, scoped := middleware.ScopedDoctor(c); scoped {
		if scopedID == "" {
			return c.JSON([]*DoctorFeeDetail{})
		}
		doctorID = scopedID // a doctor login only ever sees its own fees
	}
	details, err := h.service.ListDoctorFeeDetails(tenantID, doctorID, c.Query("dateFrom"), c.Query("dateTo"))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(details)
}
