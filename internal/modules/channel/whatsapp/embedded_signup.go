package whatsapp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
)

const embeddedMaxBodyBytes = 1 << 20 // 1 MB

type EmbeddedSignupHandler struct {
	repo           *Repository
	facebookAppID  string
	facebookSecret string
	frontendURL    string
	httpClient     *http.Client
}

func NewEmbeddedSignupHandler(repo *Repository, facebookAppID, facebookSecret, frontendURL string) *EmbeddedSignupHandler {
	return &EmbeddedSignupHandler{
		repo:           repo,
		facebookAppID:  facebookAppID,
		facebookSecret: facebookSecret,
		frontendURL:    frontendURL,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
	}
}

// GetEmbeddedSignupConfig returns config for frontend Facebook SDK
func (h *EmbeddedSignupHandler) GetConfig(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"appId":       h.facebookAppID,
		"configId":    "", // Will be set after Meta App configuration
		"redirectUri": fmt.Sprintf("%s/channels/whatsapp/callback", h.frontendURL),
	})
}

// ExchangeCodeRequest represents the request to exchange code for token
type ExchangeCodeRequest struct {
	Code string `json:"code"`
}

// ExchangeCode exchanges the authorization code for access token and creates WhatsApp account
func (h *EmbeddedSignupHandler) ExchangeCode(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var req ExchangeCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Authorization code is required",
		})
	}

	// Exchange code for access token
	tokenResp, err := h.exchangeCodeForToken(req.Code)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to exchange code: " + err.Error(),
		})
	}

	// Get WhatsApp Business Account info
	wabaInfo, err := h.getWhatsAppBusinessAccount(tokenResp.AccessToken)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to get WhatsApp Business Account: " + err.Error(),
		})
	}

	// Get phone number info
	phoneInfo, err := h.getPhoneNumberInfo(tokenResp.AccessToken, wabaInfo.WABAID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to get phone number info: " + err.Error(),
		})
	}

	// Create WhatsApp account in database
	account := &WhatsAppAccount{
		ID:                uuid.New().String(),
		TenantID:          tenantID,
		Name:              phoneInfo.DisplayPhoneNumber,
		PhoneNumberID:     phoneInfo.PhoneNumberID,
		BusinessAccountID: wabaInfo.WABAID,
		AccessToken:       tokenResp.AccessToken,
		Status:            "active",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := h.repo.Create(account); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to save WhatsApp account: " + err.Error(),
		})
	}

	// Return account without access token
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":                account.ID,
		"name":              account.Name,
		"phoneNumberId":     account.PhoneNumberID,
		"businessAccountId": account.BusinessAccountID,
		"status":            account.Status,
		"createdAt":         account.CreatedAt,
	})
}

// TokenResponse represents Facebook OAuth token response
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func (h *EmbeddedSignupHandler) exchangeCodeForToken(code string) (*TokenResponse, error) {
	tokenURL := "https://graph.facebook.com/v18.0/oauth/access_token"

	params := url.Values{}
	params.Set("client_id", h.facebookAppID)
	params.Set("client_secret", h.facebookSecret)
	params.Set("code", code)

	resp, err := h.httpClient.Post(tokenURL+"?"+params.Encode(), "application/json", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to request token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, embeddedMaxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed: %s", string(body))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}

	return &tokenResp, nil
}

// WABAInfo represents WhatsApp Business Account info
type WABAInfo struct {
	WABAID string `json:"id"`
	Name   string `json:"name"`
}

func (h *EmbeddedSignupHandler) getWhatsAppBusinessAccount(accessToken string) (*WABAInfo, error) {
	// Get shared WhatsApp Business Accounts
	url := fmt.Sprintf("https://graph.facebook.com/v18.0/debug_token?input_token=%s&access_token=%s", accessToken, accessToken)

	resp, err := h.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to debug token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, embeddedMaxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse debug token response to get WABA ID
	var debugResp struct {
		Data struct {
			GranularScopes []struct {
				Scope       string   `json:"scope"`
				TargetIDs   []string `json:"target_ids"`
			} `json:"granular_scopes"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &debugResp); err != nil {
		return nil, fmt.Errorf("failed to parse debug response: %w", err)
	}

	// Find WABA ID from granular scopes
	var wabaID string
	for _, scope := range debugResp.Data.GranularScopes {
		if scope.Scope == "whatsapp_business_messaging" && len(scope.TargetIDs) > 0 {
			wabaID = scope.TargetIDs[0]
			break
		}
	}

	if wabaID == "" {
		return nil, fmt.Errorf("no WhatsApp Business Account found in token")
	}

	return &WABAInfo{WABAID: wabaID}, nil
}

// PhoneInfo represents phone number info
type PhoneInfo struct {
	PhoneNumberID      string `json:"id"`
	DisplayPhoneNumber string `json:"display_phone_number"`
	VerifiedName       string `json:"verified_name"`
}

func (h *EmbeddedSignupHandler) getPhoneNumberInfo(accessToken, wabaID string) (*PhoneInfo, error) {
	url := fmt.Sprintf("https://graph.facebook.com/v18.0/%s/phone_numbers?access_token=%s", wabaID, accessToken)

	resp, err := h.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get phone numbers: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, embeddedMaxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var phoneResp struct {
		Data []PhoneInfo `json:"data"`
	}

	if err := json.Unmarshal(body, &phoneResp); err != nil {
		return nil, fmt.Errorf("failed to parse phone response: %w", err)
	}

	if len(phoneResp.Data) == 0 {
		return nil, fmt.Errorf("no phone numbers found")
	}

	return &phoneResp.Data[0], nil
}

// Debug endpoint to check token permissions
func (h *EmbeddedSignupHandler) DebugToken(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Token is required",
		})
	}

	url := fmt.Sprintf("https://graph.facebook.com/v18.0/debug_token?input_token=%s&access_token=%s|%s",
		token, h.facebookAppID, h.facebookSecret)

	resp, err := h.httpClient.Get(url)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to debug token: " + err.Error(),
		})
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, embeddedMaxBodyBytes))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to read response",
		})
	}

	var result map[string]interface{}
	json.Unmarshal(body, &result)

	return c.JSON(result)
}

// ProcessEmbeddedData processes the data returned from Embedded Signup
type EmbeddedSignupData struct {
	PhoneNumberID     string `json:"phone_number_id"`
	WABAId            string `json:"waba_id"`
	AccessToken       string `json:"access_token"`
	DisplayPhone      string `json:"display_phone"`
}

func (h *EmbeddedSignupHandler) ProcessEmbeddedData(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)

	var data EmbeddedSignupData
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if data.PhoneNumberID == "" || data.WABAId == "" || data.AccessToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Missing required fields: phone_number_id, waba_id, access_token",
		})
	}

	// Get phone display name if not provided
	displayName := data.DisplayPhone
	if displayName == "" {
		phoneInfo, err := h.getPhoneDetails(data.AccessToken, data.PhoneNumberID)
		if err == nil && phoneInfo != nil {
			displayName = phoneInfo.DisplayPhoneNumber
			if phoneInfo.VerifiedName != "" {
				displayName = phoneInfo.VerifiedName
			}
		}
	}

	if displayName == "" {
		displayName = "WhatsApp Business"
	}

	// Create WhatsApp account in database
	account := &WhatsAppAccount{
		ID:                uuid.New().String(),
		TenantID:          tenantID,
		Name:              displayName,
		PhoneNumberID:     data.PhoneNumberID,
		BusinessAccountID: data.WABAId,
		AccessToken:       data.AccessToken,
		Status:            "active",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := h.repo.Create(account); err != nil {
		// Check if already exists
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   true,
				"message": "This WhatsApp account is already connected",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to save WhatsApp account: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":                account.ID,
		"name":              account.Name,
		"phoneNumberId":     account.PhoneNumberID,
		"businessAccountId": account.BusinessAccountID,
		"status":            account.Status,
		"createdAt":         account.CreatedAt,
	})
}

func (h *EmbeddedSignupHandler) getPhoneDetails(accessToken, phoneNumberID string) (*PhoneInfo, error) {
	url := fmt.Sprintf("https://graph.facebook.com/v18.0/%s?access_token=%s", phoneNumberID, accessToken)

	resp, err := h.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, embeddedMaxBodyBytes))
	if err != nil {
		return nil, err
	}

	var phoneInfo PhoneInfo
	if err := json.Unmarshal(body, &phoneInfo); err != nil {
		return nil, err
	}

	return &phoneInfo, nil
}
