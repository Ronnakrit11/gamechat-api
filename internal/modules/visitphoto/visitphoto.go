// Package visitphoto stores before/after treatment photos attached to an OPD visit.
package visitphoto

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Photo struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	VisitID   string    `json:"visitId"`
	PatientID string    `json:"patientId"`
	Phase     string    `json:"phase"` // "before" | "after"
	URL       string    `json:"url"`
	Caption   string    `json:"caption"`
	CreatedBy string    `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`
}

type Repository struct{ db *storage.Postgres }

func NewRepository(db *storage.Postgres) *Repository { return &Repository{db: db} }

func (r *Repository) Create(p *Photo) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	_, err := r.db.DB.Exec(`
		INSERT INTO opd_visit_photos (id, tenant_id, visit_id, patient_id, phase, url, caption, created_by, created_at)
		SELECT $1, $2, v.id, v.patient_id, $4, $5, $6, $7, $8 FROM opd_visits v WHERE v.id = $3 AND v.tenant_id = $2`,
		p.ID, p.TenantID, p.VisitID, p.Phase, p.URL, p.Caption, p.CreatedBy, p.CreatedAt)
	return err
}

func (r *Repository) ListByVisit(tenantID, visitID string) ([]*Photo, error) {
	rows, err := r.db.DB.Query(`
		SELECT id, tenant_id, visit_id, patient_id, phase, url, COALESCE(caption,''), COALESCE(created_by,''), created_at
		FROM opd_visit_photos WHERE tenant_id = $1 AND visit_id = $2 ORDER BY created_at ASC`, tenantID, visitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	photos := []*Photo{}
	for rows.Next() {
		p := &Photo{}
		if err := rows.Scan(&p.ID, &p.TenantID, &p.VisitID, &p.PatientID, &p.Phase, &p.URL, &p.Caption, &p.CreatedBy, &p.CreatedAt); err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	return photos, nil
}

func (r *Repository) Delete(tenantID, visitID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM opd_visit_photos WHERE id = $1 AND visit_id = $2 AND tenant_id = $3`, id, visitID, tenantID)
	return err
}

type Handler struct{ repo *Repository }

func NewHandler(repo *Repository) *Handler { return &Handler{repo: repo} }

func (h *Handler) List(c *fiber.Ctx) error {
	photos, err := h.repo.ListByVisit(middleware.GetTenantID(c), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to list photos"})
	}
	return c.JSON(photos)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var req struct {
		Phase   string `json:"phase"`
		URL     string `json:"url"`
		Caption string `json:"caption"`
	}
	if err := c.BodyParser(&req); err != nil || req.URL == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "url is required"})
	}
	if req.Phase != "before" && req.Phase != "after" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "phase must be 'before' or 'after'"})
	}
	p := &Photo{TenantID: middleware.GetTenantID(c), VisitID: c.Params("id"), Phase: req.Phase, URL: req.URL, Caption: req.Caption}
	if name, ok := c.Locals("adminName").(string); ok {
		p.CreatedBy = name
	}
	if err := h.repo.Create(p); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to save photo"})
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	if err := h.repo.Delete(middleware.GetTenantID(c), c.Params("id"), c.Params("photoId")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to delete photo"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
