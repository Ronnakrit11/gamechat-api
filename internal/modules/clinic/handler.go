package clinic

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

	var cl Clinic
	if err := c.BodyParser(&cl); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	cl.TenantID = tenantID

	if cl.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Name is required"})
	}

	if err := h.service.Create(&cl); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(cl)
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	clinics, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	if clinics == nil {
		clinics = []*Clinic{}
	}
	return c.JSON(fiber.Map{"data": clinics})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	cl, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Clinic not found"})
	}
	return c.JSON(cl)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var cl Clinic
	if err := c.BodyParser(&cl); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
	}
	cl.ID = id
	cl.TenantID = tenantID

	if err := h.service.Update(&cl); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.JSON(cl)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Deleted"})
}

// --- Doctor junction ---

func (h *Handler) AddDoctor(c *fiber.Ctx) error {
	clinicID := c.Params("id")
	doctorID := c.Params("doctorId")

	if err := h.service.AddDoctor(clinicID, doctorID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Doctor added"})
}

func (h *Handler) RemoveDoctor(c *fiber.Ctx) error {
	clinicID := c.Params("id")
	doctorID := c.Params("doctorId")

	if err := h.service.RemoveDoctor(clinicID, doctorID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Doctor removed"})
}

func (h *Handler) ListDoctors(c *fiber.Ctx) error {
	clinicID := c.Params("id")

	ids, err := h.service.ListDoctorIDs(clinicID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	if ids == nil {
		ids = []string{}
	}
	return c.JSON(fiber.Map{"data": ids})
}

// --- Patient junction ---

func (h *Handler) AddPatient(c *fiber.Ctx) error {
	clinicID := c.Params("id")
	patientID := c.Params("patientId")

	if err := h.service.AddPatient(clinicID, patientID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Patient added"})
}

func (h *Handler) RemovePatient(c *fiber.Ctx) error {
	clinicID := c.Params("id")
	patientID := c.Params("patientId")

	if err := h.service.RemovePatient(clinicID, patientID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Patient removed"})
}

func (h *Handler) ListPatients(c *fiber.Ctx) error {
	clinicID := c.Params("id")

	ids, err := h.service.ListPatientIDs(clinicID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	if ids == nil {
		ids = []string{}
	}
	return c.JSON(fiber.Map{"data": ids})
}
