package telegram

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Handler struct {
	service       *Service
	pendingCodes  map[string]*PendingVerification
	pendingMu     sync.RWMutex
}

type PendingVerification struct {
	Phone       string
	CodeHash    string
	TenantID    string
	OwnerUserID string
	Name        string
	Client      *MTProtoClient
	Cancel      context.CancelFunc
	CreatedAt   time.Time
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service:      service,
		pendingCodes: make(map[string]*PendingVerification),
	}
}

type SendCodeRequest struct {
	Phone string `json:"phone"`
	Name  string `json:"name"`
}

type VerifyCodeRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

type UpdateAccountRequest struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	userIDVal := c.Locals("userId")
	if userIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	userID := userIDVal.(string)

	accounts, err := h.service.ListByOwnerUserID(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(accounts)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	account, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Account not found",
		})
	}

	return c.JSON(account)
}

func (h *Handler) SendCode(c *fiber.Ctx) error {
	tenantIDVal := c.Locals("tenantId")
	userIDVal := c.Locals("userId")
	if tenantIDVal == nil || userIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	tenantID := tenantIDVal.(string)
	ownerUserID := userIDVal.(string)

	// Check package limit before creating
	currentCount, maxAllowed, err := h.service.CheckPackageLimit(ownerUserID)
	if err != nil {
		log.Printf("Error checking package limit: %v", err)
	} else if maxAllowed > 0 && currentCount >= maxAllowed {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": fmt.Sprintf("Package limit reached. Your package allows maximum %d Telegram account(s). Please upgrade your package.", maxAllowed),
		})
	}

	var req SendCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Phone == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Phone number is required",
		})
	}

	existing, _ := h.service.GetByPhone(req.Phone)
	if existing != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "This phone number is already connected",
		})
	}

	client, err := NewMTProtoClient(req.Phone, nil)
	if err != nil {
		log.Printf("Telegram MTProto: failed to create client: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to initialize Telegram client: " + err.Error(),
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	codeHash, err := client.SendCode(ctx, req.Phone)
	if err != nil {
		cancel()
		log.Printf("Telegram MTProto: failed to send code to %s: %v", req.Phone, err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to send verification code: " + err.Error(),
		})
	}

	h.pendingMu.Lock()
	h.pendingCodes[req.Phone] = &PendingVerification{
		Phone:       req.Phone,
		CodeHash:    codeHash,
		TenantID:    tenantID,
		OwnerUserID: ownerUserID,
		Name:        req.Name,
		Client:      client,
		Cancel:      cancel,
		CreatedAt:   time.Now(),
	}
	h.pendingMu.Unlock()

	log.Printf("Telegram MTProto: sent verification code to %s", req.Phone)

	return c.JSON(fiber.Map{
		"message": "Verification code sent",
		"phone":   req.Phone,
	})
}

func (h *Handler) VerifyCode(c *fiber.Ctx) error {
	tenantIDVal := c.Locals("tenantId")
	if tenantIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	var req VerifyCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Phone == "" || req.Code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Phone and code are required",
		})
	}

	h.pendingMu.RLock()
	pending, exists := h.pendingCodes[req.Phone]
	h.pendingMu.RUnlock()

	if !exists {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No pending verification for this phone number. Please request a new code.",
		})
	}

	if time.Since(pending.CreatedAt) > 10*time.Minute {
		h.pendingMu.Lock()
		delete(h.pendingCodes, req.Phone)
		h.pendingMu.Unlock()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Verification code expired. Please request a new code.",
		})
	}

	client := pending.Client
	if client == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Session expired. Please request a new code.",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	user, err := client.VerifyCode(ctx, req.Phone, req.Code, pending.CodeHash)
	if err != nil {
		log.Printf("Telegram MTProto: verification failed for %s: %v", req.Phone, err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Verification failed: " + err.Error(),
		})
	}

	sessionData := client.GetSessionData()

	name := pending.Name
	if name == "" {
		name = user.FirstName
		if user.LastName != "" {
			name += " " + user.LastName
		}
	}

	account := &TelegramAccount{
		ID:          uuid.New().String(),
		TenantID:    pending.TenantID,
		OwnerUserID: pending.OwnerUserID,
		Name:        name,
		Phone:       req.Phone,
		UserID:      user.ID,
		Username:    user.Username,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		SessionData: sessionData,
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.service.Create(account); err != nil {
		log.Printf("Telegram MTProto: failed to save account: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save account: " + err.Error(),
		})
	}

	h.pendingMu.Lock()
	delete(h.pendingCodes, req.Phone)
	h.pendingMu.Unlock()

	log.Printf("Telegram MTProto: connected account @%s (%d) for tenant %s", user.Username, user.ID, pending.TenantID)

	return c.Status(fiber.StatusCreated).JSON(account)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	account, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Account not found",
		})
	}

	var req UpdateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Name != "" {
		account.Name = req.Name
	}
	if req.Status != "" {
		account.Status = req.Status
	}

	if err := h.service.Update(account); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(account)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	_, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Account not found",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
