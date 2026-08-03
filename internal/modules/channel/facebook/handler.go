package facebook

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service     *Service
	oauthClient *OAuthClient
	frontendURL string
}

func NewHandler(service *Service, frontendURL, appID, appSecret, apiBaseURL string) *Handler {
	redirectURI := apiBaseURL + "/api/channels/facebook/oauth/callback"
	return &Handler{
		service:     service,
		oauthClient: NewOAuthClient(appID, appSecret, redirectURI),
		frontendURL: frontendURL,
	}
}

func generateState() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

type CreatePageRequest struct {
	Name            string `json:"name"`
	PageID          string `json:"pageId"`
	PageName        string `json:"pageName"`
	PageAccessToken string `json:"pageAccessToken"`
}

type UpdatePageRequest struct {
	Name     string `json:"name"`
	PageName string `json:"pageName"`
	Status   string `json:"status"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	userIDVal := c.Locals("userId")
	if userIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	userID := userIDVal.(string)

	pages, err := h.service.ListByUserID(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to list Facebook pages",
		})
	}

	if pages == nil {
		pages = []*FacebookPage{}
	}

	return c.JSON(pages)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	tenantIDVal := c.Locals("tenantId")
	userIDVal := c.Locals("userId")
	if tenantIDVal == nil || userIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	tenantID := tenantIDVal.(string)
	userID := userIDVal.(string)

	// Check package limit before creating
	currentCount, maxAllowed, err := h.service.CheckPackageLimit(userID)
	if err != nil {
		log.Printf("Error checking package limit: %v", err)
	} else if maxAllowed > 0 && currentCount >= maxAllowed {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": fmt.Sprintf("Package limit reached. Your package allows maximum %d Facebook page(s). Please upgrade your package.", maxAllowed),
		})
	}

	var req CreatePageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Name == "" || req.PageID == "" || req.PageAccessToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name, pageId, and pageAccessToken are required",
		})
	}

	page := &FacebookPage{
		TenantID:        tenantID,
		UserID:          userID,
		Name:            req.Name,
		PageID:          req.PageID,
		PageName:        req.PageName,
		PageAccessToken: req.PageAccessToken,
		Status:          "active",
	}

	if err := h.service.Create(page); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Facebook page",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(page)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	page, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Facebook page not found",
		})
	}

	return c.JSON(page)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	var req UpdatePageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	page, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Facebook page not found",
		})
	}

	if req.Name != "" {
		page.Name = req.Name
	}
	if req.PageName != "" {
		page.PageName = req.PageName
	}
	if req.Status != "" {
		page.Status = req.Status
	}

	if err := h.service.Update(page); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update Facebook page",
		})
	}

	return c.JSON(page)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete Facebook page",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) GetWebhookURL(c *fiber.Ctx) error {
	id := c.Params("id")

	page, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Facebook page not found",
		})
	}

	webhookURL := c.BaseURL() + "/webhook/facebook/" + page.ID

	return c.JSON(fiber.Map{
		"webhookUrl": webhookURL,
	})
}

// GetOAuthURL returns the Facebook OAuth authorization URL
func (h *Handler) GetOAuthURL(c *fiber.Ctx) error {
	tenantIDVal := c.Locals("tenantId")
	if tenantIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	tenantID := tenantIDVal.(string)

	state := tenantID + ":" + generateState()
	authURL := h.oauthClient.GetAuthURL(state)

	return c.JSON(fiber.Map{
		"authUrl": authURL,
		"state":   state,
	})
}

// OAuthCallback handles the Facebook OAuth callback
func (h *Handler) OAuthCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	state := c.Query("state")
	errorMsg := c.Query("error")

	if errorMsg != "" {
		log.Printf("Facebook OAuth error: %s - %s", errorMsg, c.Query("error_description"))
		return c.Redirect(h.frontendURL + "/channels/facebook?error=" + errorMsg)
	}

	if code == "" {
		return c.Redirect(h.frontendURL + "/channels/facebook?error=no_code")
	}

	// Extract tenantID from state
	var tenantID string
	if len(state) > 36 {
		tenantID = state[:36]
	}

	// Exchange code for access token
	tokenResp, err := h.oauthClient.ExchangeCode(code)
	if err != nil {
		log.Printf("Facebook OAuth: failed to exchange code: %v", err)
		return c.Redirect(h.frontendURL + "/channels/facebook?error=token_exchange_failed")
	}

	// Get long-lived token
	longLivedToken, err := h.oauthClient.GetLongLivedToken(tokenResp.AccessToken)
	if err != nil {
		log.Printf("Facebook OAuth: failed to get long-lived token: %v", err)
		// Continue with short-lived token if long-lived fails
		longLivedToken = tokenResp
	}

	// Get user's pages
	pages, err := h.oauthClient.GetUserPages(longLivedToken.AccessToken)
	if err != nil {
		log.Printf("Facebook OAuth: failed to get pages: %v", err)
		return c.Redirect(h.frontendURL + "/channels/facebook?error=get_pages_failed")
	}

	log.Printf("Facebook OAuth: found %d pages for user", len(pages))
	for _, p := range pages {
		log.Printf("Facebook OAuth: page %s (%s)", p.Name, p.ID)
	}

	if len(pages) == 0 {
		log.Printf("Facebook OAuth: no pages found, user may not have granted pages_show_list permission")
		return c.Redirect(h.frontendURL + "/channels/facebook?error=no_pages")
	}

	// Store pages temporarily in session/query for frontend to select
	// For now, we'll redirect with page data encoded
	return c.Redirect(h.frontendURL + "/channels/facebook/select?tenant=" + tenantID + "&token=" + longLivedToken.AccessToken)
}

// ListAvailablePages lists pages available for connection after OAuth
func (h *Handler) ListAvailablePages(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Token is required",
		})
	}

	pages, err := h.oauthClient.GetUserPages(token)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get pages",
		})
	}

	return c.JSON(pages)
}

// ConnectPage connects a Facebook page after OAuth
func (h *Handler) ConnectPage(c *fiber.Ctx) error {
	tenantIDVal := c.Locals("tenantId")
	userIDVal := c.Locals("userId")
	if tenantIDVal == nil || userIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	tenantID := tenantIDVal.(string)
	userID := userIDVal.(string)

	var req struct {
		PageID          string `json:"pageId"`
		PageName        string `json:"pageName"`
		PageAccessToken string `json:"pageAccessToken"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Subscribe page to webhook
	if err := h.oauthClient.SubscribePageWebhook(req.PageID, req.PageAccessToken); err != nil {
		log.Printf("Facebook: failed to subscribe webhook: %v", err)
		// Continue anyway, webhook might already be subscribed
	}

	// Create page in database
	page := &FacebookPage{
		TenantID:        tenantID,
		UserID:          userID,
		Name:            req.PageName,
		PageID:          req.PageID,
		PageName:        req.PageName,
		PageAccessToken: req.PageAccessToken,
		Status:          "active",
	}

	log.Printf("Facebook: creating page in DB - TenantID: %s, PageID: %s, PageName: %s", tenantID, req.PageID, req.PageName)

	if err := h.service.Create(page); err != nil {
		log.Printf("Facebook: failed to create page in DB: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to connect Facebook page: " + err.Error(),
		})
	}

	log.Printf("Facebook: connected page %s (%s) for tenant %s", req.PageName, req.PageID, tenantID)

	return c.Status(fiber.StatusCreated).JSON(page)
}

// --- Persistent Menu ---

type PersistentMenuItemRequest struct {
	Type          string                      `json:"type"`
	Title         string                      `json:"title"`
	Payload       string                      `json:"payload,omitempty"`
	URL           string                      `json:"url,omitempty"`
	WebviewHeight string                      `json:"webviewHeightRatio,omitempty"`
	CallToActions []PersistentMenuItemRequest `json:"callToActions,omitempty"`
}

type SetPersistentMenuRequest struct {
	Enabled bool                        `json:"enabled"`
	Items   []PersistentMenuItemRequest `json:"items"`
}

type PersistentMenuResponse struct {
	Enabled bool                        `json:"enabled"`
	Items   []PersistentMenuItemRequest `json:"items"`
}

func toPersistentMenuItems(reqs []PersistentMenuItemRequest) []PersistentMenuItem {
	if reqs == nil {
		return nil
	}
	items := make([]PersistentMenuItem, len(reqs))
	for i, r := range reqs {
		items[i] = PersistentMenuItem{
			Type:          r.Type,
			Title:         r.Title,
			Payload:       r.Payload,
			URL:           r.URL,
			WebviewHeight: r.WebviewHeight,
			CallToActions: toPersistentMenuItems(r.CallToActions),
		}
	}
	return items
}

func fromPersistentMenuItems(items []PersistentMenuItem) []PersistentMenuItemRequest {
	if items == nil {
		return []PersistentMenuItemRequest{}
	}
	reqs := make([]PersistentMenuItemRequest, len(items))
	for i, it := range items {
		reqs[i] = PersistentMenuItemRequest{
			Type:          it.Type,
			Title:         it.Title,
			Payload:       it.Payload,
			URL:           it.URL,
			WebviewHeight: it.WebviewHeight,
			CallToActions: fromPersistentMenuItems(it.CallToActions),
		}
	}
	return reqs
}

// GetPersistentMenu returns the stored persistent menu config for a page.
func (h *Handler) GetPersistentMenu(c *fiber.Ctx) error {
	id := c.Params("id")
	items, enabled, err := h.service.GetPersistentMenu(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get persistent menu",
		})
	}
	return c.JSON(PersistentMenuResponse{
		Enabled: enabled,
		Items:   fromPersistentMenuItems(items),
	})
}

// SetPersistentMenu saves the menu config and applies it to Facebook (when enabled).
func (h *Handler) SetPersistentMenu(c *fiber.Ctx) error {
	id := c.Params("id")

	var req SetPersistentMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Basic validation
	for _, it := range req.Items {
		if it.Title == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Each menu item must have a title",
			})
		}
		if it.Type == "" {
			it.Type = "postback"
		}
		if it.Type == "postback" && it.Payload == "" {
			it.Type = "postback"
			it.Payload = it.Title
		}
	}

	items := toPersistentMenuItems(req.Items)
	if err := h.service.SetPersistentMenu(id, items, req.Enabled); err != nil {
		log.Printf("Facebook: failed to set persistent menu for page %s: %v", id, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to set persistent menu: " + err.Error(),
		})
	}

	return c.JSON(PersistentMenuResponse{
		Enabled: req.Enabled,
		Items:   fromPersistentMenuItems(items),
	})
}

// DeletePersistentMenu removes the menu from Facebook and clears the stored config.
func (h *Handler) DeletePersistentMenu(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.DeletePersistentMenu(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete persistent menu",
		})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
