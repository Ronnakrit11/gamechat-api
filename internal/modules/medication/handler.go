package medication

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

// ---- Medication Handlers ----

func (h *Handler) CreateMedication(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req struct {
		Name        string  `json:"name"`
		GenericName string  `json:"genericName"`
		Unit        string  `json:"unit"`
		Price       float64 `json:"price"`
		Stock       int     `json:"stock"`
		MinStock    int     `json:"minStock"`
		Description string  `json:"description"`
		IsActive    bool    `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Medication name is required"})
	}

	m := &Medication{
		TenantID:    tenantID,
		Name:        req.Name,
		GenericName: req.GenericName,
		Unit:        req.Unit,
		Price:       req.Price,
		Stock:       req.Stock,
		MinStock:    req.MinStock,
		Description: req.Description,
		IsActive:    req.IsActive,
	}

	if err := h.service.CreateMedication(m); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create medication: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(m)
}

func (h *Handler) ListMedications(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	meds, err := h.service.ListMedications(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch medications: " + err.Error()})
	}
	if meds == nil {
		meds = []*Medication{}
	}
	return c.JSON(meds)
}

func (h *Handler) GetMedication(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	m, err := h.service.GetMedicationByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Medication not found"})
	}
	return c.JSON(m)
}

func (h *Handler) UpdateMedication(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	m, err := h.service.GetMedicationByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Medication not found"})
	}

	var req struct {
		Name        string  `json:"name"`
		GenericName string  `json:"genericName"`
		Unit        string  `json:"unit"`
		Price       float64 `json:"price"`
		Stock       int     `json:"stock"`
		MinStock    int     `json:"minStock"`
		Description string  `json:"description"`
		IsActive    bool    `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.Name != "" {
		m.Name = req.Name
	}
	m.GenericName = req.GenericName
	m.Unit = req.Unit
	m.Price = req.Price
	m.Stock = req.Stock
	m.MinStock = req.MinStock
	m.Description = req.Description
	m.IsActive = req.IsActive

	if err := h.service.UpdateMedication(m); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update medication: " + err.Error()})
	}
	return c.JSON(m)
}

func (h *Handler) DeleteMedication(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.DeleteMedication(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete medication: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) ListLowStock(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	meds, err := h.service.ListLowStock(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch low stock: " + err.Error()})
	}
	if meds == nil {
		meds = []*Medication{}
	}
	return c.JSON(meds)
}

func (h *Handler) AdjustStock(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req struct {
		Delta int `json:"delta"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if err := h.service.AdjustStock(tenantID, id, req.Delta); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to adjust stock: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ---- Prescription Handlers ----

func (h *Handler) CreatePrescription(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req struct {
		TreatmentRecordID string `json:"treatmentRecordId"`
		PatientID         string `json:"patientId"`
		DoctorID          string `json:"doctorId"`
		Notes             string `json:"notes"`
		Items             []struct {
			MedicationID string `json:"medicationId"`
			Dosage       string `json:"dosage"`
			Frequency    string `json:"frequency"`
			Duration     string `json:"duration"`
			Quantity     int    `json:"quantity"`
			Notes        string `json:"notes"`
		} `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.TreatmentRecordID == "" || req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Treatment record ID and patient ID are required"})
	}

	p := &Prescription{
		TenantID:          tenantID,
		TreatmentRecordID: req.TreatmentRecordID,
		PatientID:         req.PatientID,
		DoctorID:          req.DoctorID,
		Status:            "pending",
		Notes:             req.Notes,
	}

	if err := h.service.CreatePrescription(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create prescription: " + err.Error()})
	}

	for _, item := range req.Items {
		pi := &PrescriptionItem{
			PrescriptionID: p.ID,
			MedicationID:   item.MedicationID,
			Dosage:         item.Dosage,
			Frequency:      item.Frequency,
			Duration:        item.Duration,
			Quantity:        item.Quantity,
			Notes:          item.Notes,
		}
		if err := h.service.AddPrescriptionItem(pi); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to add prescription item: " + err.Error()})
		}
	}

	result, _ := h.service.GetPrescriptionByID(tenantID, p.ID)
	if result != nil {
		return c.Status(fiber.StatusCreated).JSON(result)
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) GetPrescription(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	p, err := h.service.GetPrescriptionByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Prescription not found"})
	}
	return c.JSON(p)
}

func (h *Handler) ListPrescriptionsByPatient(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")

	if patientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}

	prescriptions, err := h.service.ListPrescriptionsByPatient(tenantID, patientID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch prescriptions: " + err.Error()})
	}
	if prescriptions == nil {
		prescriptions = []*Prescription{}
	}
	return c.JSON(prescriptions)
}

func (h *Handler) DispensePrescription(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.DispensePrescription(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to dispense: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}
