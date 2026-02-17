package upload

import (
	"context"
	"io"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Handler struct {
	r2 *storage.R2Storage
}

func NewHandler(r2 *storage.R2Storage) *Handler {
	return &Handler{r2: r2}
}

func (h *Handler) Upload(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "No file uploaded",
		})
	}

	// Validate file type
	contentType := file.Header.Get("Content-Type")
	if !isValidFileType(contentType) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid file type. Only images and PDF are allowed.",
		})
	}

	// Validate file size (max 10MB)
	if file.Size > 10*1024*1024 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "File too large. Maximum size is 10MB.",
		})
	}

	// Read file content
	f, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to read file",
		})
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to read file data",
		})
	}

	// Upload to R2
	folder := "messages/" + tenantID
	url, err := h.r2.UploadFile(context.Background(), data, contentType, folder)
	if err != nil {
		log.Printf("Failed to upload file to R2: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to upload file",
		})
	}

	return c.JSON(fiber.Map{
		"url":         url,
		"contentType": contentType,
		"size":        file.Size,
	})
}

func isValidFileType(contentType string) bool {
	validTypes := map[string]bool{
		"image/jpeg":      true,
		"image/png":       true,
		"image/gif":       true,
		"image/webp":      true,
		"application/pdf": true,
	}
	return validTypes[contentType]
}
