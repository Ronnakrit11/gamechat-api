package instagram

import (
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateAccountRequest struct {
	Name               string `json:"name"`
	InstagramAccountID string `json:"instagramAccountId"`
	Username           string `json:"username"`
	AccessToken        string `json:"accessToken"`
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

	accounts, err := h.service.ListByUserID(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Hide access tokens
	for _, acc := range accounts {
		acc.AccessToken = ""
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

	account.AccessToken = ""
	return c.JSON(account)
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
			"error": fmt.Sprintf("Package limit reached. Your package allows maximum %d Instagram account(s). Please upgrade your package.", maxAllowed),
		})
	}

	var req CreateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	account := &InstagramAccount{
		TenantID:           tenantID,
		UserID:             userID,
		Name:               req.Name,
		InstagramAccountID: req.InstagramAccountID,
		Username:           req.Username,
		AccessToken:        req.AccessToken,
		Status:             "active",
	}

	if err := h.service.Create(account); err != nil {
		log.Printf("Instagram: failed to create account: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create account: " + err.Error(),
		})
	}

	log.Printf("Instagram: created account %s (%s) for tenant %s", req.Username, req.InstagramAccountID, tenantID)

	account.AccessToken = ""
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

	account.AccessToken = ""
	return c.JSON(account)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) GetWebhookURL(c *fiber.Ctx) error {
	id := c.Params("id")

	account, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Account not found",
		})
	}

	webhookURL := "https://game.expert8sols.com/webhook/instagram/" + account.InstagramAccountID

	return c.JSON(fiber.Map{
		"webhookUrl": webhookURL,
	})
}

func (h *Handler) GetOAuthURL(c *fiber.Ctx) error {
	clientID := os.Getenv("INSTAGRAM_APP_ID")
	if clientID == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "INSTAGRAM_APP_ID is not configured",
		})
	}
	redirectURI := os.Getenv("INSTAGRAM_REDIRECT_URI")
	if redirectURI == "" {
		redirectURI = "https://web.expert8sols.com/channels/instagram/callback"
	}

	state := fmt.Sprintf("%d", os.Getpid())

	// Instagram API with Instagram Login: the instagram_business_* scopes belong to this flow.
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", instagramLoginScopes)
	params.Set("state", state)
	params.Set("force_reauth", "true")
	authURL := instagramAuthorizeURL + "?" + params.Encode()

	return c.JSON(fiber.Map{
		"authUrl": authURL,
		"state":   state,
	})
}

type InstagramOAuthCallbackRequest struct {
	Code string `json:"code"`
}

type FacebookTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type FacebookPageData struct {
	ID                       string `json:"id"`
	Name                     string `json:"name"`
	AccessToken              string `json:"access_token"`
	InstagramBusinessAccount *struct {
		ID string `json:"id"`
	} `json:"instagram_business_account"`
}

type FacebookPagesResponse struct {
	Data   []FacebookPageData `json:"data"`
	Paging *struct {
		Next    string `json:"next"`
		Cursors *struct {
			After string `json:"after"`
		} `json:"cursors"`
	} `json:"paging"`
}

func (h *Handler) OAuthCallback(c *fiber.Ctx) error {
	tenantIDVal := c.Locals("tenantId")
	userIDVal := c.Locals("userId")
	if tenantIDVal == nil || userIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	tenantID := tenantIDVal.(string)
	userID := userIDVal.(string)

	var req InstagramOAuthCallbackRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Authorization code is required",
		})
	}

	clientID := os.Getenv("INSTAGRAM_APP_ID")
	clientSecret := os.Getenv("INSTAGRAM_APP_SECRET")
	if clientID == "" || clientSecret == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Instagram app credentials are not configured on the server",
		})
	}
	redirectURI := os.Getenv("INSTAGRAM_REDIRECT_URI")
	if redirectURI == "" {
		redirectURI = "https://web.expert8sols.com/channels/instagram/callback"
	}

	short, err := exchangeInstagramCode(clientID, clientSecret, redirectURI, req.Code)
	if err != nil {
		log.Printf("Instagram OAuth: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to exchange authorization code",
		})
	}

	token := short.AccessToken
	if long, err := exchangeInstagramLongLived(clientSecret, token); err != nil {
		log.Printf("Instagram OAuth: long-lived token exchange failed, using short-lived: %v", err)
	} else {
		token = long
	}

	profile, err := fetchInstagramProfile(token)
	if err != nil || profile.UserID == "" {
		log.Printf("Instagram OAuth: failed to fetch profile (user_id %s): %v", short.UserID, err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Could not read the Instagram account. Make sure it is a Business or Creator account.",
		})
	}
	name := profile.Name
	if name == "" {
		name = profile.Username
	}

	account := &InstagramAccount{
		TenantID:           tenantID,
		UserID:             userID,
		Name:               name,
		InstagramAccountID: profile.UserID,
		Username:           profile.Username,
		AccessToken:        token,
		Status:             "active",
	}
	if err := h.service.Upsert(account); err != nil {
		log.Printf("Instagram OAuth: failed to save account @%s: %v", profile.Username, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save account",
		})
	}

	// Incoming DMs only arrive once this account is subscribed to the app's webhook fields.
	if err := subscribeInstagramWebhook(profile.UserID, token); err != nil {
		log.Printf("Instagram OAuth: failed to subscribe webhook for @%s: %v", profile.Username, err)
	} else {
		log.Printf("Instagram OAuth: subscribed webhook for @%s (%s)", profile.Username, profile.UserID)
	}

	log.Printf("Instagram OAuth: connected @%s (%s) for tenant %s", profile.Username, profile.UserID, tenantID)
	account.AccessToken = ""
	return c.JSON(fiber.Map{
		"accounts": []*InstagramAccount{account},
		"message":  "Successfully connected 1 Instagram account(s)",
	})
}
