package integration

import (
	"context"
	"encoding/json"
	"io"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type PACSHandler struct {
	service *Service
	r2      *storage.R2Storage
}

func NewPACSHandler(service *Service, r2 *storage.R2Storage) *PACSHandler {
	return &PACSHandler{service: service, r2: r2}
}

type PACSStudyRequest struct {
	ExternalID       string          `json:"externalId"`
	PatientHN        string          `json:"patientHn"`
	AccessionNumber  string          `json:"accessionNumber"`
	StudyType        string          `json:"studyType"`
	StudyDescription string          `json:"studyDescription"`
	BodyPart         string          `json:"bodyPart"`
	Findings         string          `json:"findings"`
	Impression       string          `json:"impression"`
	RadiologistName  string          `json:"radiologistName"`
	PerformedAt      string          `json:"performedAt"`
	Status           string          `json:"status"`
	ViewerURL        string          `json:"viewerUrl"`
	ImageURLs        []string        `json:"imageUrls"`
	RawData          json.RawMessage `json:"rawData,omitempty"`
}

// IngestStudy handles POST /api/integration/pacs/studies
// Accepts JSON body. For image upload, use multipart/form-data with "images" files + "data" JSON field.
func (h *PACSHandler) IngestStudy(c *fiber.Ctx) error {
	tenantID, _ := c.Locals("tenantId").(string)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": true, "message": "Tenant not identified"})
	}

	var req PACSStudyRequest

	contentType := c.Get("Content-Type")
	isMultipart := len(contentType) > 19 && contentType[:19] == "multipart/form-data"

	if isMultipart {
		// Parse JSON from "data" field
		dataField := c.FormValue("data")
		if dataField == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Missing 'data' JSON field in multipart request"})
		}
		if err := json.Unmarshal([]byte(dataField), &req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid JSON in 'data' field"})
		}

		// Upload images from "images" files
		form, err := c.MultipartForm()
		if err == nil && form != nil {
			files := form.File["images"]
			for _, file := range files {
				f, err := file.Open()
				if err != nil {
					continue
				}
				data, err := io.ReadAll(f)
				f.Close()
				if err != nil {
					continue
				}

				ct := file.Header.Get("Content-Type")
				if ct == "" {
					ct = "image/jpeg"
				}
				folder := "integration/pacs/" + tenantID
				url, err := h.r2.UploadFile(context.Background(), data, ct, folder)
				if err != nil {
					log.Printf("Failed to upload PACS image to R2: %v", err)
					continue
				}
				req.ImageURLs = append(req.ImageURLs, url)
			}
		}
	} else {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
		}
	}

	study := &PACSStudy{
		ExternalID:       req.ExternalID,
		PatientHN:        req.PatientHN,
		AccessionNumber:  req.AccessionNumber,
		StudyType:        req.StudyType,
		StudyDescription: req.StudyDescription,
		BodyPart:         req.BodyPart,
		Findings:         req.Findings,
		Impression:       req.Impression,
		RadiologistName:  req.RadiologistName,
		Status:           req.Status,
		ViewerURL:        req.ViewerURL,
		ImageURLs:        req.ImageURLs,
		RawData:          req.RawData,
	}
	if req.PerformedAt != "" {
		if t, err := parseTime(req.PerformedAt); err == nil {
			study.PerformedAt = &t
		}
	}

	if err := h.service.IngestPACSStudy(tenantID, study); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(study)
}

// List handles GET /api/integration/pacs/studies
func (h *PACSHandler) List(c *fiber.Ctx) error {
	tenantID, _ := c.Locals("tenantId").(string)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": true, "message": "Tenant not identified"})
	}

	studies, err := h.service.ListPACSStudies(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list studies: " + err.Error()})
	}
	if studies == nil {
		studies = []*PACSStudy{}
	}
	return c.JSON(studies)
}

// GetByID handles GET /api/integration/pacs/studies/:id
func (h *PACSHandler) GetByID(c *fiber.Ctx) error {
	tenantID, _ := c.Locals("tenantId").(string)
	id := c.Params("id")

	study, err := h.service.GetPACSStudy(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Study not found"})
	}
	return c.JSON(study)
}

// SyncToOPD handles POST /api/integration/pacs/studies/:id/sync
func (h *PACSHandler) SyncToOPD(c *fiber.Ctx) error {
	tenantID, _ := c.Locals("tenantId").(string)
	id := c.Params("id")

	if err := h.service.SyncPACSToOPD(tenantID, id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "PACS study synced to OPD"})
}
