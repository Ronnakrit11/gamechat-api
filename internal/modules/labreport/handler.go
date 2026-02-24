package labreport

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

type CreateLabRequest struct {
	PatientID    string `json:"patientId"`
	TestName     string `json:"testName"`
	TestCategory string `json:"testCategory"`
	Result       string `json:"result"`
	NormalRange  string `json:"normalRange"`
	Unit         string `json:"unit"`
	IsAbnormal   bool   `json:"isAbnormal"`
	ImageURL     string `json:"imageUrl"`
	Notes        string `json:"notes"`
	TestedAt     string `json:"testedAt"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	visitID := c.Params("id")

	var req CreateLabRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.TestName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Test name is required"})
	}

	l := &LabResult{
		TenantID:     tenantID,
		VisitID:      visitID,
		PatientID:    req.PatientID,
		TestName:     req.TestName,
		TestCategory: req.TestCategory,
		Result:       req.Result,
		NormalRange:  req.NormalRange,
		Unit:         req.Unit,
		IsAbnormal:   req.IsAbnormal,
		ImageURL:     req.ImageURL,
		Notes:        req.Notes,
	}

	if req.TestedAt != "" {
		if t, err := time.Parse(time.RFC3339, req.TestedAt); err == nil {
			l.TestedAt = t
		}
	}

	if l.TestCategory == "" {
		l.TestCategory = "lab"
	}

	if err := h.service.Create(l); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create lab result: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(l)
}

func (h *Handler) ListByVisit(c *fiber.Ctx) error {
	visitID := c.Params("id")

	results, err := h.service.ListByVisit(visitID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch lab results: " + err.Error()})
	}
	if results == nil {
		results = []*LabResult{}
	}
	return c.JSON(results)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	labID := c.Params("labId")

	var req CreateLabRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	l := &LabResult{
		ID:           labID,
		TenantID:     tenantID,
		TestName:     req.TestName,
		TestCategory: req.TestCategory,
		Result:       req.Result,
		NormalRange:  req.NormalRange,
		Unit:         req.Unit,
		IsAbnormal:   req.IsAbnormal,
		ImageURL:     req.ImageURL,
		Notes:        req.Notes,
	}

	if req.TestedAt != "" {
		if t, err := time.Parse(time.RFC3339, req.TestedAt); err == nil {
			l.TestedAt = t
		}
	} else {
		l.TestedAt = time.Now()
	}

	if err := h.service.Update(l); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update lab result: " + err.Error()})
	}

	return c.JSON(l)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	labID := c.Params("labId")

	if err := h.service.Delete(tenantID, labID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete lab result: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
