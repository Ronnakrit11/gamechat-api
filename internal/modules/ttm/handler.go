package ttm

import (
	"strconv"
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

// ==================== Records ====================

func (h *Handler) CreateRecord(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		PatientID       string `json:"patientId"`
		VisitDate       string `json:"visitDate"`
		ChiefComplaint string `json:"chiefComplaint"`
		PresentIllness  string `json:"presentIllness"`
		TTMHistory      string `json:"ttmHistory"`
		DominantElement string `json:"dominantElement"`
		TTMSymptoms     string `json:"ttmSymptoms"`
		Diagnosis       string `json:"diagnosis"`
		DiseaseGroup    string `json:"diseaseGroup"`
		SoapSubjective  string `json:"soapSubjective"`
		SoapObjective   string `json:"soapObjective"`
		SoapAssessment  string `json:"soapAssessment"`
		SoapPlan        string `json:"soapPlan"`
		Notes           string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}
	visitDate := req.VisitDate
	if visitDate == "" {
		visitDate = time.Now().Format("2006-01-02")
	}
	rec := &TTMRecord{
		TenantID:        tenantID,
		PatientID:       req.PatientID,
		VisitDate:       visitDate,
		ChiefComplaint:  req.ChiefComplaint,
		PresentIllness:  req.PresentIllness,
		TTMHistory:      req.TTMHistory,
		DominantElement: req.DominantElement,
		TTMSymptoms:     req.TTMSymptoms,
		Diagnosis:       req.Diagnosis,
		DiseaseGroup:    req.DiseaseGroup,
		SoapSubjective:  req.SoapSubjective,
		SoapObjective:   req.SoapObjective,
		SoapAssessment:  req.SoapAssessment,
		SoapPlan:        req.SoapPlan,
		Notes:           req.Notes,
		Status:          "in_progress",
	}
	if err := h.service.CreateRecord(rec); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create record: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(rec)
}

func (h *Handler) GetRecord(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	rec, err := h.service.GetRecord(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Record not found"})
	}
	return c.JSON(rec)
}

func (h *Handler) ListRecords(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	date := c.Query("date")
	patientID := c.Query("patientId")
	list, err := h.service.ListRecords(tenantID, date, patientID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list records: " + err.Error()})
	}
	if list == nil {
		list = []*TTMRecord{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdateRecord(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	rec, err := h.service.GetRecord(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Record not found"})
	}
	var req struct {
		ChiefComplaint  string `json:"chiefComplaint"`
		PresentIllness  string `json:"presentIllness"`
		TTMHistory      string `json:"ttmHistory"`
		DominantElement string `json:"dominantElement"`
		TTMSymptoms     string `json:"ttmSymptoms"`
		Diagnosis       string `json:"diagnosis"`
		DiseaseGroup    string `json:"diseaseGroup"`
		SoapSubjective  string `json:"soapSubjective"`
		SoapObjective   string `json:"soapObjective"`
		SoapAssessment  string `json:"soapAssessment"`
		SoapPlan        string `json:"soapPlan"`
		Status          string `json:"status"`
		Notes           string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	rec.ChiefComplaint = req.ChiefComplaint
	rec.PresentIllness = req.PresentIllness
	rec.TTMHistory = req.TTMHistory
	rec.DominantElement = req.DominantElement
	rec.TTMSymptoms = req.TTMSymptoms
	rec.Diagnosis = req.Diagnosis
	rec.DiseaseGroup = req.DiseaseGroup
	rec.SoapSubjective = req.SoapSubjective
	rec.SoapObjective = req.SoapObjective
	rec.SoapAssessment = req.SoapAssessment
	rec.SoapPlan = req.SoapPlan
	if req.Status != "" {
		rec.Status = req.Status
	}
	rec.Notes = req.Notes
	if err := h.service.UpdateRecord(rec); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update record: " + err.Error()})
	}
	return c.JSON(rec)
}

func (h *Handler) DeleteRecord(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteRecord(tenantID, c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete record: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

// ---- Record Images ----

func (h *Handler) AddRecordImage(c *fiber.Ctx) error {
	recordID := c.Params("id")
	var req struct {
		ImageURL  string `json:"imageUrl"`
		Caption   string `json:"caption"`
		SortOrder int    `json:"sortOrder"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	img := &TTMRecordImage{
		RecordID:  recordID,
		ImageURL:  req.ImageURL,
		Caption:   req.Caption,
		SortOrder: req.SortOrder,
	}
	if err := h.service.AddRecordImage(img); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to add image: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(img)
}

func (h *Handler) ListRecordImages(c *fiber.Ctx) error {
	recordID := c.Params("id")
	imgs, err := h.service.ListRecordImages(recordID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch images: " + err.Error()})
	}
	if imgs == nil {
		imgs = []TTMRecordImage{}
	}
	return c.JSON(imgs)
}

func (h *Handler) DeleteRecordImage(c *fiber.Ctx) error {
	if err := h.service.DeleteRecordImage(c.Params("imageId")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete image: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

// ==================== Treatment Types ====================

func (h *Handler) CreateTreatmentType(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Name               string  `json:"name"`
		Category           string  `json:"category"`
		DefaultDurationMin int     `json:"defaultDurationMin"`
		Price              float64 `json:"price"`
		IsActive           bool    `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Name is required"})
	}
	if req.Category == "" {
		req.Category = "thai"
	}
	tt := &TTMTreatmentType{
		TenantID:           tenantID,
		Name:               req.Name,
		Category:           req.Category,
		DefaultDurationMin: req.DefaultDurationMin,
		Price:              req.Price,
		IsActive:           req.IsActive,
	}
	if err := h.service.CreateTreatmentType(tt); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(tt)
}

func (h *Handler) ListTreatmentTypes(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	list, err := h.service.ListTreatmentTypes(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMTreatmentType{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdateTreatmentType(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	list, _ := h.service.ListTreatmentTypes(tenantID)
	var tt *TTMTreatmentType
	for _, t := range list {
		if t.ID == id {
			tt = t
			break
		}
	}
	if tt == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Not found"})
	}
	var req struct {
		Name               string  `json:"name"`
		Category           string  `json:"category"`
		DefaultDurationMin int     `json:"defaultDurationMin"`
		Price              float64 `json:"price"`
		IsActive           bool    `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name != "" {
		tt.Name = req.Name
	}
	if req.Category != "" {
		tt.Category = req.Category
	}
	tt.DefaultDurationMin = req.DefaultDurationMin
	tt.Price = req.Price
	tt.IsActive = req.IsActive
	if err := h.service.UpdateTreatmentType(tt); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update: " + err.Error()})
	}
	return c.JSON(tt)
}

func (h *Handler) DeleteTreatmentType(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteTreatmentType(tenantID, c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

// ==================== Treatments ====================

func (h *Handler) CreateTreatment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		RecordID        string `json:"recordId"`
		PatientID       string `json:"patientId"`
		TreatmentTypeID string `json:"treatmentTypeId"`
		DurationMin     int    `json:"durationMin"`
		Positions       string `json:"positions"`
		TherapistID     string `json:"therapistId"`
		Notes           string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}
	if req.Positions == "" {
		req.Positions = "[]"
	}
	t := &TTMTreatment{
		TenantID:        tenantID,
		RecordID:        req.RecordID,
		PatientID:       req.PatientID,
		TreatmentTypeID: req.TreatmentTypeID,
		DurationMin:     req.DurationMin,
		Positions:       req.Positions,
		TherapistID:     req.TherapistID,
		Notes:           req.Notes,
	}
	if err := h.service.CreateTreatment(t); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create treatment: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(t)
}

func (h *Handler) GetTreatment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	t, err := h.service.GetTreatment(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Treatment not found"})
	}
	return c.JSON(t)
}

func (h *Handler) ListTreatments(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")
	recordID := c.Query("recordId")
	list, err := h.service.ListTreatments(tenantID, patientID, recordID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMTreatment{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdateTreatment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	t, err := h.service.GetTreatment(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Treatment not found"})
	}
	var req struct {
		TreatmentTypeID string `json:"treatmentTypeId"`
		DurationMin     int    `json:"durationMin"`
		Positions       string `json:"positions"`
		TherapistID     string `json:"therapistId"`
		Notes           string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	t.TreatmentTypeID = req.TreatmentTypeID
	t.DurationMin = req.DurationMin
	if req.Positions != "" {
		t.Positions = req.Positions
	}
	t.TherapistID = req.TherapistID
	t.Notes = req.Notes
	if err := h.service.UpdateTreatment(t); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update: " + err.Error()})
	}
	return c.JSON(t)
}

func (h *Handler) DeleteTreatment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteTreatment(tenantID, c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

// ==================== Herbs ====================

func (h *Handler) CreateHerb(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Name       string     `json:"name"`
		ThaiName   string     `json:"thaiName"`
		Properties string     `json:"properties"`
		Unit       string     `json:"unit"`
		Stock      int        `json:"stock"`
		MinStock   int        `json:"minStock"`
		ExpiryDate *time.Time `json:"expiryDate"`
		IsActive   bool       `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Name is required"})
	}
	herb := &TTMHerb{
		TenantID:   tenantID,
		Name:       req.Name,
		ThaiName:   req.ThaiName,
		Properties: req.Properties,
		Unit:       req.Unit,
		Stock:      req.Stock,
		MinStock:   req.MinStock,
		ExpiryDate: req.ExpiryDate,
		IsActive:   req.IsActive,
	}
	if err := h.service.CreateHerb(herb); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create herb: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(herb)
}

func (h *Handler) ListHerbs(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	list, err := h.service.ListHerbs(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list herbs: " + err.Error()})
	}
	if list == nil {
		list = []*TTMHerb{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdateHerb(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")
	list, _ := h.service.ListHerbs(tenantID)
	var herb *TTMHerb
	for _, hr := range list {
		if hr.ID == id {
			herb = hr
			break
		}
	}
	if herb == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Herb not found"})
	}
	var req struct {
		Name       string     `json:"name"`
		ThaiName   string     `json:"thaiName"`
		Properties string     `json:"properties"`
		Unit       string     `json:"unit"`
		Stock      int        `json:"stock"`
		MinStock   int        `json:"minStock"`
		ExpiryDate *time.Time `json:"expiryDate"`
		IsActive   bool       `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name != "" {
		herb.Name = req.Name
	}
	herb.ThaiName = req.ThaiName
	herb.Properties = req.Properties
	herb.Unit = req.Unit
	herb.Stock = req.Stock
	herb.MinStock = req.MinStock
	herb.ExpiryDate = req.ExpiryDate
	herb.IsActive = req.IsActive
	if err := h.service.UpdateHerb(herb); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update herb: " + err.Error()})
	}
	return c.JSON(herb)
}

func (h *Handler) DeleteHerb(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteHerb(tenantID, c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete herb: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) ListLowStockHerbs(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	list, err := h.service.ListLowStockHerbs(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMHerb{}
	}
	return c.JSON(list)
}

func (h *Handler) ListExpiringHerbs(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	withinDays, _ := strconv.Atoi(c.Query("days", "30"))
	list, err := h.service.ListExpiringHerbs(tenantID, withinDays)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMHerb{}
	}
	return c.JSON(list)
}

func (h *Handler) AdjustHerbStock(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Delta int `json:"delta"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if err := h.service.AdjustHerbStock(tenantID, c.Params("id"), req.Delta); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to adjust stock: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Formulas ====================

func (h *Handler) CreateFormula(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Name              string           `json:"name"`
		FormulaType       string           `json:"formulaType"`
		Indication        string           `json:"indication"`
		UsageInstruction  string           `json:"usageInstruction"`
		IsActive          bool             `json:"isActive"`
		Items             []TTMFormulaItem `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Name is required"})
	}
	if req.FormulaType == "" {
		req.FormulaType = "standard"
	}
	f := &TTMFormula{
		TenantID:         tenantID,
		Name:             req.Name,
		FormulaType:      req.FormulaType,
		Indication:       req.Indication,
		UsageInstruction: req.UsageInstruction,
		IsActive:         req.IsActive,
		Items:            req.Items,
	}
	if err := h.service.CreateFormula(f); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create formula: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(f)
}

func (h *Handler) GetFormula(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	f, err := h.service.GetFormula(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Formula not found"})
	}
	return c.JSON(f)
}

func (h *Handler) ListFormulas(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	formulaType := c.Query("type")
	list, err := h.service.ListFormulas(tenantID, formulaType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMFormula{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdateFormula(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	f, err := h.service.GetFormula(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Formula not found"})
	}
	var req struct {
		Name              string           `json:"name"`
		FormulaType       string           `json:"formulaType"`
		Indication        string           `json:"indication"`
		UsageInstruction  string           `json:"usageInstruction"`
		IsActive          bool             `json:"isActive"`
		Items             []TTMFormulaItem `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name != "" {
		f.Name = req.Name
	}
	if req.FormulaType != "" {
		f.FormulaType = req.FormulaType
	}
	f.Indication = req.Indication
	f.UsageInstruction = req.UsageInstruction
	f.IsActive = req.IsActive
	if req.Items != nil {
		f.Items = req.Items
	}
	if err := h.service.UpdateFormula(f); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update: " + err.Error()})
	}
	return c.JSON(f)
}

func (h *Handler) DeleteFormula(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteFormula(tenantID, c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

// ==================== Prescriptions ====================

func (h *Handler) CreatePrescription(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		RecordID  string                  `json:"recordId"`
		PatientID string                  `json:"patientId"`
		DoctorID  string                  `json:"doctorId"`
		Notes     string                  `json:"notes"`
		Items     []TTMPrescriptionItem   `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}
	p := &TTMPrescription{
		TenantID:  tenantID,
		RecordID:  req.RecordID,
		PatientID: req.PatientID,
		DoctorID:  req.DoctorID,
		Status:    "pending",
		Notes:     req.Notes,
		Items:     req.Items,
	}
	if err := h.service.CreatePrescription(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create prescription: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) GetPrescription(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	p, err := h.service.GetPrescription(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Prescription not found"})
	}
	return c.JSON(p)
}

func (h *Handler) ListPrescriptions(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")
	list, err := h.service.ListPrescriptions(tenantID, patientID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMPrescription{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdatePrescriptionStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if err := h.service.UpdatePrescriptionStatus(tenantID, c.Params("id"), req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update status: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ==================== Packages ====================

func (h *Handler) CreatePackage(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Name          string             `json:"name"`
		Description   string             `json:"description"`
		OriginalPrice float64            `json:"originalPrice"`
		SellingPrice  float64            `json:"sellingPrice"`
		TotalSessions int                `json:"totalSessions"`
		ValidityDays  int                `json:"validityDays"`
		IsActive      bool               `json:"isActive"`
		Items         []TTMPackageItem   `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Name is required"})
	}
	p := &TTMPackage{
		TenantID:      tenantID,
		Name:          req.Name,
		Description:   req.Description,
		OriginalPrice: req.OriginalPrice,
		SellingPrice:  req.SellingPrice,
		TotalSessions: req.TotalSessions,
		ValidityDays:  req.ValidityDays,
		IsActive:      req.IsActive,
		Items:         req.Items,
	}
	if err := h.service.CreatePackage(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create package: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) GetPackage(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	p, err := h.service.GetPackage(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Package not found"})
	}
	return c.JSON(p)
}

func (h *Handler) ListPackages(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	list, err := h.service.ListPackages(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMPackage{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdatePackage(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	p, err := h.service.GetPackage(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Package not found"})
	}
	var req struct {
		Name          string             `json:"name"`
		Description   string             `json:"description"`
		OriginalPrice float64            `json:"originalPrice"`
		SellingPrice  float64            `json:"sellingPrice"`
		TotalSessions int                `json:"totalSessions"`
		ValidityDays  int                `json:"validityDays"`
		IsActive      bool               `json:"isActive"`
		Items         []TTMPackageItem   `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	p.Description = req.Description
	p.OriginalPrice = req.OriginalPrice
	p.SellingPrice = req.SellingPrice
	p.TotalSessions = req.TotalSessions
	p.ValidityDays = req.ValidityDays
	p.IsActive = req.IsActive
	if req.Items != nil {
		p.Items = req.Items
	}
	if err := h.service.UpdatePackage(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update: " + err.Error()})
	}
	return c.JSON(p)
}

func (h *Handler) DeletePackage(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeletePackage(tenantID, c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

// ---- Purchases ----

func (h *Handler) CreatePurchase(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		PackageID string  `json:"packageId"`
		PatientID string  `json:"patientId"`
		PricePaid float64 `json:"pricePaid"`
		Notes     string  `json:"notes"`
		CreatedBy string  `json:"createdBy"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.PackageID == "" || req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Package ID and Patient ID are required"})
	}
	// Get package info for defaults
	pkg, err := h.service.GetPackage(tenantID, req.PackageID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Package not found"})
	}
	pricePaid := req.PricePaid
	if pricePaid == 0 {
		pricePaid = pkg.SellingPrice
	}
	purchase := &TTMPackagePurchase{
		TenantID:      tenantID,
		PackageID:     req.PackageID,
		PackageName:   pkg.Name,
		PatientID:     req.PatientID,
		PricePaid:     pricePaid,
		TotalSessions: pkg.TotalSessions,
		Notes:         req.Notes,
		CreatedBy:     req.CreatedBy,
	}
	if err := h.service.CreatePurchase(purchase); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create purchase: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(purchase)
}

func (h *Handler) GetPurchase(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	p, err := h.service.GetPurchase(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Purchase not found"})
	}
	return c.JSON(p)
}

func (h *Handler) ListPurchases(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")
	status := c.Query("status")
	list, err := h.service.ListPurchases(tenantID, patientID, status)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMPackagePurchase{}
	}
	return c.JSON(list)
}

func (h *Handler) UsePackageSession(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		PackageItemID string `json:"packageItemId"`
		TherapistID   string `json:"therapistId"`
		Notes         string `json:"notes"`
		CreatedBy     string `json:"createdBy"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	log, err := h.service.UsePackageSession(tenantID, c.Params("id"), req.PackageItemID, req.TherapistID, req.Notes, req.CreatedBy)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(log)
}

func (h *Handler) ListUsageLogs(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	purchaseID := c.Query("purchaseId")
	list, err := h.service.ListUsageLogs(tenantID, purchaseID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMPackageUsageLog{}
	}
	return c.JSON(list)
}

// ==================== Appointments ====================

func (h *Handler) CreateAppointment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		PatientID         string `json:"patientId"`
		AppointmentType   string `json:"appointmentType"`
		AppointmentDate   string `json:"appointmentDate"`
		StartTime         string `json:"startTime"`
		EndTime           string `json:"endTime"`
		PackagePurchaseID string `json:"packagePurchaseId"`
		TherapistID       string `json:"therapistId"`
		Notes             string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}
	if req.AppointmentType == "" {
		req.AppointmentType = "massage"
	}
	if req.AppointmentDate == "" {
		req.AppointmentDate = time.Now().Format("2006-01-02")
	}
	a := &TTMAppointment{
		TenantID:          tenantID,
		PatientID:         req.PatientID,
		AppointmentType:   req.AppointmentType,
		AppointmentDate:   req.AppointmentDate,
		StartTime:         req.StartTime,
		EndTime:           req.EndTime,
		PackagePurchaseID: req.PackagePurchaseID,
		TherapistID:       req.TherapistID,
		Notes:             req.Notes,
		Status:            "scheduled",
	}
	if err := h.service.CreateAppointment(a); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create appointment: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(a)
}

func (h *Handler) GetAppointment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	a, err := h.service.GetAppointment(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Appointment not found"})
	}
	return c.JSON(a)
}

func (h *Handler) ListAppointments(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	date := c.Query("date")
	appointmentType := c.Query("type")
	list, err := h.service.ListAppointments(tenantID, date, appointmentType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMAppointment{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdateAppointment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	a, err := h.service.GetAppointment(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Appointment not found"})
	}
	var req struct {
		AppointmentType string `json:"appointmentType"`
		AppointmentDate string `json:"appointmentDate"`
		StartTime       string `json:"startTime"`
		EndTime         string `json:"endTime"`
		TherapistID     string `json:"therapistId"`
		Status          string `json:"status"`
		Notes           string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.AppointmentType != "" {
		a.AppointmentType = req.AppointmentType
	}
	if req.AppointmentDate != "" {
		a.AppointmentDate = req.AppointmentDate
	}
	a.StartTime = req.StartTime
	a.EndTime = req.EndTime
	a.TherapistID = req.TherapistID
	if req.Status != "" {
		a.Status = req.Status
	}
	a.Notes = req.Notes
	if err := h.service.UpdateAppointment(a); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update: " + err.Error()})
	}
	return c.JSON(a)
}

func (h *Handler) UpdateAppointmentStatus(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if err := h.service.UpdateAppointmentStatus(tenantID, c.Params("id"), req.Status); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update status: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) DeleteAppointment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteAppointment(tenantID, c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

// ==================== Assessments ====================

func (h *Handler) CreateAssessment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		PatientID   string `json:"patientId"`
		RecordID    string `json:"recordId"`
		TreatmentID string `json:"treatmentId"`
		Phase       string `json:"phase"`
		PainScore   int    `json:"painScore"`
		ROMData     string `json:"romData"`
		Notes       string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.PatientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}
	if req.Phase == "" {
		req.Phase = "pre"
	}
	if req.ROMData == "" {
		req.ROMData = "{}"
	}
	a := &TTMAssessment{
		TenantID:    tenantID,
		PatientID:   req.PatientID,
		RecordID:    req.RecordID,
		TreatmentID: req.TreatmentID,
		Phase:       req.Phase,
		PainScore:   req.PainScore,
		ROMData:     req.ROMData,
		Notes:       req.Notes,
	}
	if err := h.service.CreateAssessment(a); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create assessment: " + err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(a)
}

func (h *Handler) GetAssessment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	a, err := h.service.GetAssessment(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Assessment not found"})
	}
	return c.JSON(a)
}

func (h *Handler) ListAssessments(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")
	recordID := c.Query("recordId")
	phase := c.Query("phase")
	list, err := h.service.ListAssessments(tenantID, patientID, recordID, phase)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list: " + err.Error()})
	}
	if list == nil {
		list = []*TTMAssessment{}
	}
	return c.JSON(list)
}

func (h *Handler) UpdateAssessment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	a, err := h.service.GetAssessment(tenantID, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Assessment not found"})
	}
	var req struct {
		Phase     string `json:"phase"`
		PainScore int    `json:"painScore"`
		ROMData   string `json:"romData"`
		Notes     string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	if req.Phase != "" {
		a.Phase = req.Phase
	}
	a.PainScore = req.PainScore
	if req.ROMData != "" {
		a.ROMData = req.ROMData
	}
	a.Notes = req.Notes
	if err := h.service.UpdateAssessment(a); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update: " + err.Error()})
	}
	return c.JSON(a)
}

func (h *Handler) DeleteAssessment(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if err := h.service.DeleteAssessment(tenantID, c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete: " + err.Error()})
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) CompareAssessments(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	patientID := c.Query("patientId")
	recordID := c.Query("recordId")
	if patientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Patient ID is required"})
	}
	compare, err := h.service.CompareAssessments(tenantID, patientID, recordID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to compare: " + err.Error()})
	}
	return c.JSON(compare)
}
