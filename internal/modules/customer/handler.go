package customer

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

// ==================== Segment Handlers ====================

func (h *Handler) ListSegments(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	segs, err := h.service.ListSegments(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if segs == nil {
		segs = []*Segment{}
	}
	return c.JSON(segs)
}

func (h *Handler) CreateSegment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	s := &Segment{}
	if err := c.BodyParser(s); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	s.TenantID = tenantID
	if err := h.service.CreateSegment(s); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(s)
}

func (h *Handler) GetSegment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	s, err := h.service.GetSegment(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(s)
}

func (h *Handler) UpdateSegment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	s := &Segment{}
	if err := c.BodyParser(s); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	s.TenantID = tenantID
	s.ID = c.Params("id")
	if err := h.service.UpdateSegment(s); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(s)
}

func (h *Handler) DeleteSegment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteSegment(tenantID, c.Params("id")); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Customer Handlers ====================

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	segmentID := c.Query("segmentId")
	tier := c.Query("tier")
	search := c.Query("search")

	customers, err := h.service.List(tenantID, segmentID, tier, search)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if customers == nil {
		customers = []*Customer{}
	}
	return c.JSON(customers)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cust := &Customer{}
	if err := c.BodyParser(cust); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	cust.TenantID = tenantID
	if err := h.service.Create(cust); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(cust)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cust, err := h.service.Get(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(cust)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	cust := &Customer{}
	if err := c.BodyParser(cust); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	cust.TenantID = tenantID
	cust.ID = c.Params("id")
	if err := h.service.Update(cust); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cust)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.Delete(tenantID, c.Params("id")); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Activity Handlers ====================

func (h *Handler) ListActivities(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	customerID := c.Query("customerId")
	actType := c.Query("type")
	activities, err := h.service.ListActivities(tenantID, customerID, actType)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if activities == nil {
		activities = []*Activity{}
	}
	return c.JSON(activities)
}

func (h *Handler) CreateActivity(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	a := &Activity{}
	if err := c.BodyParser(a); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	a.TenantID = tenantID
	if adminName := c.Locals("adminName"); adminName != nil {
		a.CreatedBy = adminName.(string)
	}
	if err := h.service.CreateActivity(a); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(a)
}

// ==================== Dashboard ====================

func (h *Handler) GetDashboard(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	stats, err := h.service.GetDashboard(tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

// ==================== Tags ====================

func (h *Handler) AddTag(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var body struct {
		Tag string `json:"tag"`
	}
	if err := c.BodyParser(&body); err != nil || body.Tag == "" {
		return c.Status(400).JSON(fiber.Map{"error": "tag is required"})
	}
	if err := h.service.AddTag(tenantID, c.Params("id"), body.Tag); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) RemoveTag(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var body struct {
		Tag string `json:"tag"`
	}
	if err := c.BodyParser(&body); err != nil || body.Tag == "" {
		return c.Status(400).JSON(fiber.Map{"error": "tag is required"})
	}
	if err := h.service.RemoveTag(tenantID, c.Params("id"), body.Tag); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
