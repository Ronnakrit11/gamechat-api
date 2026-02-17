package line

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service    *Service
	apiBaseURL string
}

func NewHandler(service *Service, apiBaseURL string) *Handler {
	return &Handler{
		service:    service,
		apiBaseURL: apiBaseURL,
	}
}

type CreateRequest struct {
	Name          string `json:"name"`
	ChannelID     string `json:"channelId"`
	ChannelSecret string `json:"channelSecret"`
	AccessToken   string `json:"accessToken"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	accounts, err := h.service.List(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch LINE accounts",
		})
	}

	return c.JSON(accounts)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	tenantID := middleware.GetTenantID(c)

	// Check package limit before creating
	currentCount, maxAllowed, err := h.service.CheckPackageLimit(userID, "line")
	if err != nil {
		log.Printf("Error checking package limit: %v", err)
	} else if maxAllowed > 0 && currentCount >= maxAllowed {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": fmt.Sprintf("Package limit reached. Your package allows maximum %d LINE account(s). Please upgrade your package.", maxAllowed),
		})
	}

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name == "" || req.ChannelID == "" || req.ChannelSecret == "" || req.AccessToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "All fields are required",
		})
	}

	// Validate credentials first
	client := NewClient(req.AccessToken)
	botInfo, err := client.ValidateCredentials()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid LINE credentials: " + err.Error(),
		})
	}

	// Use bot display name if name is not provided
	if req.Name == "" && botInfo.DisplayName != "" {
		req.Name = botInfo.DisplayName
	}

	account, err := h.service.Create(tenantID, userID, req.Name, req.ChannelID, req.ChannelSecret, req.AccessToken)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	// Auto-set webhook URL
	webhookURL := h.apiBaseURL + "/webhook/line/" + account.ID
	if err := client.SetWebhookURL(webhookURL); err != nil {
		log.Printf("LINE: failed to set webhook URL for account %s: %v", account.ID, err)
		// Don't fail the request, just log the error
	} else {
		log.Printf("LINE: auto-set webhook URL for account %s: %s", account.ID, webhookURL)
	}

	return c.Status(fiber.StatusCreated).JSON(account)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	id := c.Params("id")

	account, err := h.service.GetByID(userID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "LINE account not found",
		})
	}

	return c.JSON(account)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	id := c.Params("id")

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	account, err := h.service.Update(userID, id, req.Name, req.ChannelID, req.ChannelSecret, req.AccessToken)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.JSON(account)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	id := c.Params("id")

	if err := h.service.Delete(userID, id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) GetWebhookURL(c *fiber.Ctx) error {
	id := c.Params("id")
	baseURL := c.BaseURL()

	webhookURL := baseURL + "/webhook/line/" + id

	return c.JSON(fiber.Map{
		"webhookUrl": webhookURL,
	})
}

// Quick Reply Handlers

type QuickReplyRequest struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	SortOrder int    `json:"sortOrder"`
}

func (h *Handler) ListQuickReplies(c *fiber.Ctx) error {
	lineAccountID := c.Params("id")

	replies, err := h.service.ListQuickReplies(lineAccountID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch quick replies",
		})
	}

	if replies == nil {
		replies = []*QuickReply{}
	}

	return c.JSON(replies)
}

func (h *Handler) CreateQuickReply(c *fiber.Ctx) error {
	lineAccountID := c.Params("id")

	var req QuickReplyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Title == "" || req.Content == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Title and content are required",
		})
	}

	reply, err := h.service.CreateQuickReply(lineAccountID, req.Title, req.Content, req.SortOrder)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(reply)
}

func (h *Handler) UpdateQuickReply(c *fiber.Ctx) error {
	replyID := c.Params("replyId")

	var req QuickReplyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	reply, err := h.service.UpdateQuickReply(replyID, req.Title, req.Content, req.SortOrder)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.JSON(reply)
}

func (h *Handler) DeleteQuickReply(c *fiber.Ctx) error {
	replyID := c.Params("replyId")

	if err := h.service.DeleteQuickReply(replyID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// UpdateMissingAvatars updates avatars for all LINE conversations that don't have one
func (h *Handler) UpdateMissingAvatars(c *fiber.Ctx) error {
	updated, err := h.service.UpdateMissingAvatars()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"updated": updated,
	})
}
