package inbox

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type CustomerInfo struct {
	ConversationID string    `json:"conversationId"`
	Phone          string    `json:"phone"`
	Email          string    `json:"email"`
	Address        string    `json:"address"`
	Notes          string    `json:"notes"`
	CustomField1   string    `json:"customField1"`
	CustomField2   string    `json:"customField2"`
	CustomField3   string    `json:"customField3"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

func (r *Repository) EnsureCustomerInfoTable() {
	r.db.DB.Exec(`
		CREATE TABLE IF NOT EXISTS customer_info (
			conversation_id UUID PRIMARY KEY REFERENCES conversations(id) ON DELETE CASCADE,
			phone VARCHAR(50) DEFAULT '',
			email VARCHAR(255) DEFAULT '',
			address TEXT DEFAULT '',
			notes TEXT DEFAULT '',
			custom_field_1 TEXT DEFAULT '',
			custom_field_2 TEXT DEFAULT '',
			custom_field_3 TEXT DEFAULT '',
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
}

func (r *Repository) GetCustomerInfo(conversationID string) (*CustomerInfo, error) {
	info := &CustomerInfo{ConversationID: conversationID}
	err := r.db.DB.QueryRow(`
		SELECT COALESCE(phone, ''), COALESCE(email, ''), COALESCE(address, ''),
		       COALESCE(notes, ''), COALESCE(custom_field_1, ''), COALESCE(custom_field_2, ''),
		       COALESCE(custom_field_3, ''), COALESCE(updated_at, NOW())
		FROM customer_info WHERE conversation_id = $1
	`, conversationID).Scan(
		&info.Phone, &info.Email, &info.Address,
		&info.Notes, &info.CustomField1, &info.CustomField2,
		&info.CustomField3, &info.UpdatedAt,
	)
	if err != nil {
		// Return empty info if not found
		return &CustomerInfo{ConversationID: conversationID}, nil
	}
	return info, nil
}

func (r *Repository) SaveCustomerInfo(info *CustomerInfo) error {
	_, err := r.db.DB.Exec(`
		INSERT INTO customer_info (conversation_id, phone, email, address, notes, custom_field_1, custom_field_2, custom_field_3, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		ON CONFLICT (conversation_id) DO UPDATE SET
			phone = EXCLUDED.phone,
			email = EXCLUDED.email,
			address = EXCLUDED.address,
			notes = EXCLUDED.notes,
			custom_field_1 = EXCLUDED.custom_field_1,
			custom_field_2 = EXCLUDED.custom_field_2,
			custom_field_3 = EXCLUDED.custom_field_3,
			updated_at = NOW()
	`, info.ConversationID, info.Phone, info.Email, info.Address, info.Notes, info.CustomField1, info.CustomField2, info.CustomField3)
	return err
}

// Handler methods

func (h *Handler) GetCustomerInfo(c *fiber.Ctx) error {
	_ = middleware.GetTenantID(c)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id is required"})
	}

	info, err := h.service.repo.GetCustomerInfo(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(info)
}

func (h *Handler) SaveCustomerInfo(c *fiber.Ctx) error {
	_ = middleware.GetTenantID(c)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id is required"})
	}

	var info CustomerInfo
	if err := c.BodyParser(&info); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	info.ConversationID = id

	if err := h.service.repo.SaveCustomerInfo(&info); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true})
}
