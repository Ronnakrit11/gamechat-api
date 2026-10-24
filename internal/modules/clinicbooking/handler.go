package clinicbooking

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) GetSettings(c *fiber.Ctx) error {
	st, err := h.service.GetSettings(middleware.GetTenantID(c))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	st.Slip2GoSecret = "" // never echo the secret back
	return c.JSON(st)
}

func (h *Handler) SaveSettings(c *fiber.Ctx) error {
	var st Settings
	if err := c.BodyParser(&st); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}
	st.TenantID = middleware.GetTenantID(c)
	if err := h.service.SaveSettings(&st); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return h.GetSettings(c)
}

func (h *Handler) ListItems(c *fiber.Ctx) error {
	items, err := h.service.ListItems(middleware.GetTenantID(c))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if items == nil {
		items = []*Item{}
	}
	return c.JSON(items)
}

func (h *Handler) SaveItemConfig(c *fiber.Ctx) error {
	var cfg ItemConfig
	if err := c.BodyParser(&cfg); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}
	cfg.ItemType, cfg.ItemID = c.Params("type"), c.Params("id")
	if err := h.service.SaveItemConfig(middleware.GetTenantID(c), &cfg); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cfg)
}

func (h *Handler) ListReservations(c *fiber.Ctx) error {
	from := c.Query("from", time.Now().In(bangkok).Format("2006-01-02"))
	to := c.Query("to", time.Now().In(bangkok).AddDate(0, 0, 30).Format("2006-01-02"))
	list, err := h.service.ListReservations(middleware.GetTenantID(c), from, to)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if list == nil {
		list = []*Reservation{}
	}
	return c.JSON(list)
}
