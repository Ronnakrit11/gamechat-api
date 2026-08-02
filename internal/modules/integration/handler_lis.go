package integration

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"
)

type LISHandler struct {
	service *Service
}

func NewLISHandler(service *Service) *LISHandler {
	return &LISHandler{service: service}
}

type LISResultRequest struct {
	ExternalID   string          `json:"externalId"`
	PatientHN    string          `json:"patientHn"`
	OrderNumber  string          `json:"orderNumber"`
	TestCode     string          `json:"testCode"`
	TestName     string          `json:"testName"`
	TestCategory string          `json:"testCategory"`
	ResultValue  string          `json:"resultValue"`
	ResultUnit   string          `json:"resultUnit"`
	NormalRange  string          `json:"normalRange"`
	IsAbnormal   bool            `json:"isAbnormal"`
	Status       string          `json:"status"`
	PerformedAt  string          `json:"performedAt"`
	ReportedBy   string          `json:"reportedBy"`
	RawData      json.RawMessage `json:"rawData,omitempty"`
}

// IngestResults handles POST /api/integration/lis/results
// Accepts a single object or an array of objects.
func (h *LISHandler) IngestResults(c *fiber.Ctx) error {
	tenantID, _ := c.Locals("tenantId").(string)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": true, "message": "Tenant not identified"})
	}

	body := c.Body()

	// Try to parse as array first
	var batchReq []LISResultRequest
	if err := json.Unmarshal(body, &batchReq); err != nil {
		// Try single object
		var singleReq LISResultRequest
		if err2 := json.Unmarshal(body, &singleReq); err2 != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body. Expected JSON object or array."})
		}
		batchReq = []LISResultRequest{singleReq}
	}

	if len(batchReq) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Empty request body"})
	}

	var results []*LabResult
	for _, req := range batchReq {
		l := &LabResult{
			ExternalID:   req.ExternalID,
			PatientHN:    req.PatientHN,
			OrderNumber:  req.OrderNumber,
			TestCode:     req.TestCode,
			TestName:     req.TestName,
			TestCategory: req.TestCategory,
			ResultValue:  req.ResultValue,
			ResultUnit:   req.ResultUnit,
			NormalRange:  req.NormalRange,
			IsAbnormal:   req.IsAbnormal,
			Status:       req.Status,
			ReportedBy:   req.ReportedBy,
			RawData:      req.RawData,
		}
		if req.PerformedAt != "" {
			if t, err := parseTime(req.PerformedAt); err == nil {
				l.PerformedAt = &t
			}
		}
		results = append(results, l)
	}

	success, errors, _ := h.service.IngestLabResultBatch(tenantID, results)

	status := fiber.StatusCreated
	if len(errors) > 0 && success == 0 {
		status = fiber.StatusBadRequest
	} else if len(errors) > 0 {
		status = fiber.StatusMultiStatus
	}

	return c.Status(status).JSON(fiber.Map{
		"success": success,
		"failed":  len(errors),
		"errors":  errors,
		"results": results,
	})
}

// List handles GET /api/integration/lis/results
func (h *LISHandler) List(c *fiber.Ctx) error {
	tenantID, _ := c.Locals("tenantId").(string)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": true, "message": "Tenant not identified"})
	}

	results, err := h.service.ListLabResults(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list lab results: " + err.Error()})
	}
	if results == nil {
		results = []*LabResult{}
	}
	return c.JSON(results)
}

// GetByID handles GET /api/integration/lis/results/:id
func (h *LISHandler) GetByID(c *fiber.Ctx) error {
	tenantID, _ := c.Locals("tenantId").(string)
	id := c.Params("id")

	result, err := h.service.GetLabResult(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Lab result not found"})
	}
	return c.JSON(result)
}

// SyncToOPD handles POST /api/integration/lis/results/:id/sync
func (h *LISHandler) SyncToOPD(c *fiber.Ctx) error {
	tenantID, _ := c.Locals("tenantId").(string)
	id := c.Params("id")

	if err := h.service.SyncLabToOPD(tenantID, id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Lab result synced to OPD"})
}
