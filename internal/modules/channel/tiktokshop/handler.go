package tiktokshop

import (
	"crypto/rand"
	"encoding/hex"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

type Handler struct {
	service     *Service
	frontendURL string
}

func NewHandler(service *Service, frontendURL string) *Handler {
	return &Handler{
		service:     service,
		frontendURL: frontendURL,
	}
}

type CreateRequest struct {
	Name      string `json:"name"`
	AppKey    string `json:"appKey"`
	AppSecret string `json:"appSecret"`
}

type UpdateRequest struct {
	Name      string `json:"name"`
	AppKey    string `json:"appKey"`
	AppSecret string `json:"appSecret"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	accounts, err := h.service.List(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to fetch TikTok Shop accounts",
		})
	}

	if accounts == nil {
		accounts = []*TikTokShopAccount{}
	}

	return c.JSON(accounts)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name == "" || req.AppKey == "" || req.AppSecret == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "All fields are required",
		})
	}

	account, err := h.service.Create(tenantID, req.Name, req.AppKey, req.AppSecret)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(account)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	account, err := h.service.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "TikTok Shop account not found",
		})
	}

	return c.JSON(account)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	var req UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	account, err := h.service.Update(tenantID, id, req.Name, req.AppKey, req.AppSecret)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": err.Error(),
		})
	}

	return c.JSON(account)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	if err := h.service.Delete(tenantID, id); err != nil {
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

	webhookURL := baseURL + "/webhook/tiktokshop/" + id

	return c.JSON(fiber.Map{
		"webhookUrl": webhookURL,
	})
}

// OAuth flow handlers

func (h *Handler) GetAuthURL(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	id := c.Params("id")

	account, err := h.service.repo.GetByID(tenantID, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "TikTok Shop account not found",
		})
	}

	// Generate state with account ID
	stateBytes := make([]byte, 16)
	rand.Read(stateBytes)
	state := id + ":" + hex.EncodeToString(stateBytes)

	// Build redirect URI
	baseURL := c.BaseURL()
	redirectURI := baseURL + "/api/channels/tiktokshop/oauth/callback"

	client := NewClient(account.AppKey, account.AppSecret, "", "")
	authURL := client.GetAuthURL(redirectURI, state)

	return c.JSON(fiber.Map{
		"authUrl": authURL,
		"state":   state,
	})
}

func (h *Handler) OAuthCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	state := c.Query("state")

	if code == "" {
		log.Printf("TikTok OAuth callback: missing code")
		return c.Redirect(h.frontendURL + "/channels/tiktokshop?error=missing_code")
	}

	// Extract account ID from state
	var accountID string
	if len(state) > 36 {
		accountID = state[:36]
	} else {
		log.Printf("TikTok OAuth callback: invalid state")
		return c.Redirect(h.frontendURL + "/channels/tiktokshop?error=invalid_state")
	}

	// Get account
	account, err := h.service.repo.GetByIDWithSecret(accountID)
	if err != nil {
		log.Printf("TikTok OAuth callback: account not found: %v", err)
		return c.Redirect(h.frontendURL + "/channels/tiktokshop?error=account_not_found")
	}

	// Exchange code for token
	client := NewClient(account.AppKey, account.AppSecret, "", "")
	tokenResp, err := client.ExchangeCodeForToken(code)
	if err != nil {
		log.Printf("TikTok OAuth callback: failed to exchange code: %v", err)
		return c.Redirect(h.frontendURL + "/channels/tiktokshop?error=token_exchange_failed")
	}

	// Get authorized shops
	client.AccessToken = tokenResp.AccessToken
	shops, err := client.GetAuthorizedShops()
	if err != nil {
		log.Printf("TikTok OAuth callback: failed to get shops: %v", err)
		return c.Redirect(h.frontendURL + "/channels/tiktokshop?error=get_shops_failed")
	}

	// Use first shop
	var shopID, shopCipher, shopName string
	if len(shops) > 0 {
		shopID = shops[0].ID
		shopCipher = shops[0].Cipher
		shopName = shops[0].Name
	}

	// Update account with tokens
	err = h.service.UpdateTokens(
		accountID,
		tokenResp.AccessToken,
		tokenResp.RefreshToken,
		shopID,
		shopCipher,
		shopName,
		tokenResp.AccessTokenExpireIn,
	)
	if err != nil {
		log.Printf("TikTok OAuth callback: failed to update tokens: %v", err)
		return c.Redirect(h.frontendURL + "/channels/tiktokshop?error=update_failed")
	}

	log.Printf("TikTok Shop account connected: %s, shop: %s", accountID, shopName)
	return c.Redirect(h.frontendURL + "/channels/tiktokshop?success=true&shop=" + shopName)
}
