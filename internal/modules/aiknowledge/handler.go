package aiknowledge

import (
	"bytes"
	"context"
	"io"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/ledongthuc/pdf"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Handler struct {
	service *Service
	r2      *storage.R2Storage
}

func NewHandler(service *Service, r2 *storage.R2Storage) *Handler {
	return &Handler{service: service, r2: r2}
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	items, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if items == nil {
		items = []*AIKnowledgeFile{}
	}

	return c.JSON(items)
}

func (h *Handler) Upload(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "No file uploaded"})
	}

	// Validate file type
	contentType := file.Header.Get("Content-Type")
	if !isValidDocType(contentType, file.Filename) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file type. Only PDF and DOCX files are allowed.",
		})
	}

	// Validate file size (max 20MB)
	if file.Size > 20*1024*1024 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "File too large. Maximum size is 20MB.",
		})
	}

	// Read file content
	f, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read file"})
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read file data"})
	}

	// Upload to R2
	folder := "ai-knowledge/" + tenantID
	url, err := h.r2.UploadFile(context.Background(), data, contentType, folder)
	if err != nil {
		log.Printf("Failed to upload file to R2: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to upload file"})
	}

	// Determine file type
	fileType := "pdf"
	if contentType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document" ||
		hasExtension(file.Filename, ".docx") {
		fileType = "docx"
	}

	// Extract text server-side if PDF; otherwise use frontend-provided content
	extractedContent := c.FormValue("content", "")
	if fileType == "pdf" {
		if text, err := extractPDFText(data); err == nil && strings.TrimSpace(text) != "" {
			extractedContent = text
		}
	}

	// Create DB record
	item := &AIKnowledgeFile{
		TenantID: tenantID,
		FileName: file.Filename,
		FileURL:  url,
		FileType: fileType,
		FileSize: file.Size,
		Content:  extractedContent,
		IsActive: true,
	}

	if err := h.service.Create(item); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *Handler) UpdateContent(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	id := c.Params("id")

	var req struct {
		Content string `json:"content"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if err := h.service.UpdateContent(tenantID, id, req.Content); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	item, _ := h.service.GetByID(tenantID, id)
	return c.JSON(item)
}

func (h *Handler) ToggleActive(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	id := c.Params("id")

	var req struct {
		IsActive bool `json:"isActive"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if err := h.service.ToggleActive(tenantID, id, req.IsActive); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"id": id, "isActive": req.IsActive})
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	id := c.Params("id")

	// Get file info to delete from R2
	item, err := h.service.GetByID(tenantID, id)
	if err == nil && item.FileURL != "" {
		_ = h.r2.DeleteFile(context.Background(), item.FileURL)
	}

	if err := h.service.Delete(tenantID, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func isValidDocType(contentType string, filename string) bool {
	validTypes := map[string]bool{
		"application/pdf": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	}
	if validTypes[contentType] {
		return true
	}
	// Fallback: check extension
	return hasExtension(filename, ".pdf") || hasExtension(filename, ".docx")
}

func hasExtension(filename, ext string) bool {
	if len(filename) < len(ext) {
		return false
	}
	return filename[len(filename)-len(ext):] == ext
}

func extractPDFText(data []byte) (string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			continue
		}
		sb.WriteString(text)
		sb.WriteString("\n\n")
	}
	return sb.String(), nil
}
