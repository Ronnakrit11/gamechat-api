package patient

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

// DoctorPatientIDs returns the ids of patients a doctor has an appointment or OPD visit with.
type DoctorPatientIDs func(tenantID, doctorID string) (map[string]bool, error)

type Handler struct {
	doctorPatients DoctorPatientIDs
	service        *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// SetDoctorPatientIDs enables per-doctor patient lists for doctor logins.
func (h *Handler) SetDoctorPatientIDs(fn DoctorPatientIDs) { h.doctorPatients = fn }

type CreatePatientRequest struct {
	FirstName           string `json:"firstName"`
	LastName            string `json:"lastName"`
	IDCard              string `json:"idCard"`
	DateOfBirth         string `json:"dateOfBirth"`
	Gender              string `json:"gender"`
	BloodType           string `json:"bloodType"`
	Address             string `json:"address"`
	Phone               string `json:"phone"`
	Email               string `json:"email"`
	Allergies           string `json:"allergies"`
	ChronicDiseases     string `json:"chronicDiseases"`
	Notes               string `json:"notes"`
	HNNumber            string `json:"hnNumber"`
	EmergencyContact    string `json:"emergencyContact"`
	EmergencyPhone      string `json:"emergencyPhone"`
	Occupation          string `json:"occupation"`
	Nationality         string `json:"nationality"`
	Religion            string `json:"religion"`
	MaritalStatus       string `json:"maritalStatus"`
	PastMedicalHistory  string `json:"pastMedicalHistory"`
	PastSurgicalHistory string `json:"pastSurgicalHistory"`
	FamilyHistory       string `json:"familyHistory"`
	SocialHistory       string `json:"socialHistory"`
	CurrentMedications  string `json:"currentMedications"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreatePatientRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.FirstName == "" || req.LastName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "First name and last name are required"})
	}

	p := &Patient{
		TenantID:            tenantID,
		FirstName:           req.FirstName,
		LastName:            req.LastName,
		IDCard:              req.IDCard,
		Gender:              req.Gender,
		BloodType:           req.BloodType,
		Address:             req.Address,
		Phone:               req.Phone,
		Email:               req.Email,
		Allergies:           req.Allergies,
		ChronicDiseases:     req.ChronicDiseases,
		Notes:               req.Notes,
		HNNumber:            req.HNNumber,
		EmergencyContact:    req.EmergencyContact,
		EmergencyPhone:      req.EmergencyPhone,
		Occupation:          req.Occupation,
		Nationality:         req.Nationality,
		Religion:            req.Religion,
		MaritalStatus:       req.MaritalStatus,
		PastMedicalHistory:  req.PastMedicalHistory,
		PastSurgicalHistory: req.PastSurgicalHistory,
		FamilyHistory:       req.FamilyHistory,
		SocialHistory:       req.SocialHistory,
		CurrentMedications:  req.CurrentMedications,
	}

	if req.DateOfBirth != "" {
		dob, err := time.Parse("2006-01-02", req.DateOfBirth)
		if err == nil {
			p.DateOfBirth = &dob
		}
	}

	if err := h.service.Create(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create patient: " + err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	search := c.Query("search")

	var patients []*Patient
	var err error

	if search != "" {
		patients, err = h.service.Search(tenantID, search)
	} else {
		patients, err = h.service.List(tenantID)
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch patients: " + err.Error()})
	}

	if patients == nil {
		patients = []*Patient{}
	}

	// Doctor logins only see patients they have an appointment or visit with
	if doctorID, scoped := middleware.ScopedDoctor(c); scoped {
		allowed := map[string]bool{}
		if doctorID != "" && h.doctorPatients != nil {
			allowed, err = h.doctorPatients(tenantID, doctorID)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to fetch patients"})
			}
		}
		own := []*Patient{}
		for _, p := range patients {
			if allowed[p.ID] {
				own = append(own, p)
			}
		}
		patients = own
	}

	return c.JSON(patients)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	p, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Patient not found"})
	}

	return c.JSON(p)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	p, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Patient not found"})
	}

	var req CreatePatientRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}

	if req.FirstName != "" {
		p.FirstName = req.FirstName
	}
	if req.LastName != "" {
		p.LastName = req.LastName
	}
	p.IDCard = req.IDCard
	p.Gender = req.Gender
	p.BloodType = req.BloodType
	p.Address = req.Address
	p.Phone = req.Phone
	p.Email = req.Email
	p.Allergies = req.Allergies
	p.ChronicDiseases = req.ChronicDiseases
	p.Notes = req.Notes
	p.HNNumber = req.HNNumber
	p.EmergencyContact = req.EmergencyContact
	p.EmergencyPhone = req.EmergencyPhone
	p.Occupation = req.Occupation
	p.Nationality = req.Nationality
	p.Religion = req.Religion
	p.MaritalStatus = req.MaritalStatus
	p.PastMedicalHistory = req.PastMedicalHistory
	p.PastSurgicalHistory = req.PastSurgicalHistory
	p.FamilyHistory = req.FamilyHistory
	p.SocialHistory = req.SocialHistory
	p.CurrentMedications = req.CurrentMedications

	if req.DateOfBirth != "" {
		dob, err := time.Parse("2006-01-02", req.DateOfBirth)
		if err == nil {
			p.DateOfBirth = &dob
		}
	}

	if err := h.service.Update(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to update patient: " + err.Error()})
	}

	return c.JSON(p)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete patient: " + err.Error()})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) LinkConversation(c *fiber.Ctx) error {
	patientID := c.Params("id")
	conversationID := c.Params("conversationId")

	if err := h.service.LinkConversation(patientID, conversationID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to link conversation: " + err.Error()})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) UnlinkConversation(c *fiber.Ctx) error {
	patientID := c.Params("id")
	conversationID := c.Params("conversationId")

	if err := h.service.UnlinkConversation(patientID, conversationID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to unlink conversation: " + err.Error()})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *Handler) GetByConversation(c *fiber.Ctx) error {
	conversationID := c.Params("id")

	p, err := h.service.GetByConversation(conversationID)
	if err != nil {
		return c.JSON(nil)
	}

	return c.JSON(p)
}
