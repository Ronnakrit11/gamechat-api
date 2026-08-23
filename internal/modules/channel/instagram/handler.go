package instagram

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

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
		clientID = os.Getenv("FACEBOOK_APP_ID")
	}
	redirectURI := os.Getenv("INSTAGRAM_REDIRECT_URI")
	if redirectURI == "" {
		redirectURI = "https://web.expert8sols.com/channels/instagram/callback"
	}

	state := fmt.Sprintf("%d", os.Getpid())

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	// Instagram API with Facebook Login scopes. The instagram_business_* names
	// belong to Instagram Login (api.instagram.com) and are rejected here.
	params.Set("scope", "instagram_basic,instagram_manage_messages,pages_show_list,pages_read_engagement,pages_manage_metadata")
	params.Set("response_type", "code")
	params.Set("state", state)
	// Without this, Facebook silently reuses whatever Pages/assets were
	// granted on a prior login (e.g. from connecting a Facebook Page) instead
	// of re-showing the asset picker with Instagram-linked Pages included.
	params.Set("auth_type", "rerequest")

	authURL := "https://www.facebook.com/v21.0/dialog/oauth?" + params.Encode()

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
	if clientID == "" {
		clientID = os.Getenv("FACEBOOK_APP_ID")
	}
	clientSecret := os.Getenv("INSTAGRAM_APP_SECRET")
	if clientSecret == "" {
		clientSecret = os.Getenv("FACEBOOK_APP_SECRET")
	}
	redirectURI := os.Getenv("INSTAGRAM_REDIRECT_URI")
	if redirectURI == "" {
		redirectURI = "https://web.expert8sols.com/channels/instagram/callback"
	}

	tokenURL := "https://graph.facebook.com/v21.0/oauth/access_token"
	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("redirect_uri", redirectURI)
	data.Set("code", req.Code)

	resp, err := http.Post(tokenURL, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		log.Printf("Instagram OAuth: failed to exchange code: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to exchange authorization code",
		})
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("Instagram OAuth token response: %s", string(body))

	var tokenResp FacebookTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to parse token response",
		})
	}

	if tokenResp.AccessToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to get access token",
		})
	}

	userAccessToken := tokenResp.AccessToken
	if longLived, err := exchangeLongLivedToken(clientID, clientSecret, userAccessToken); err != nil {
		log.Printf("Instagram OAuth: failed to get long-lived token, falling back to short-lived: %v", err)
	} else {
		userAccessToken = longLived
	}

	// /me/accounts paginates (this API doesn't always include a "next" URL,
	// only cursors) and a batch can come back shorter than the requested
	// limit while still carrying a valid "after" cursor for more results —
	// so the only reliable stop condition is "no after cursor" (or an empty
	// batch, as a safety net against an infinite loop on a misbehaving cursor).
	const pageBatchLimit = 100
	const maxPageBatches = 20 // hard safety cap: up to 2000 pages
	var allPages []FacebookPageData
	afterCursor := ""
	for batch := 0; batch < maxPageBatches; batch++ {
		pagesURL := fmt.Sprintf("%s/me/accounts?fields=id,name,access_token,instagram_business_account&limit=%d&access_token=%s", GraphAPIURL, pageBatchLimit, userAccessToken)
		if afterCursor != "" {
			pagesURL += "&after=" + url.QueryEscape(afterCursor)
		}

		pagesResp, err := http.Get(pagesURL)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to fetch pages",
			})
		}

		pagesBody, _ := io.ReadAll(pagesResp.Body)
		pagesResp.Body.Close()
		log.Printf("Instagram OAuth pages response: %s", string(pagesBody))

		var pages FacebookPagesResponse
		if err := json.Unmarshal(pagesBody, &pages); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to parse pages response",
			})
		}

		allPages = append(allPages, pages.Data...)

		if len(pages.Data) == 0 || pages.Paging == nil || pages.Paging.Cursors == nil || pages.Paging.Cursors.After == "" || pages.Paging.Cursors.After == afterCursor {
			break
		}
		afterCursor = pages.Paging.Cursors.After
	}

	var connectedAccounts []*InstagramAccount
	for _, page := range allPages {
		if page.InstagramBusinessAccount == nil {
			continue
		}

		igID := page.InstagramBusinessAccount.ID
		igURL := fmt.Sprintf("%s/%s?fields=id,username,name&access_token=%s", GraphAPIURL, igID, page.AccessToken)
		igResp, err := http.Get(igURL)
		if err != nil {
			log.Printf("Instagram OAuth: failed to fetch IG account %s: %v", igID, err)
			continue
		}

		igBody, _ := io.ReadAll(igResp.Body)
		igResp.Body.Close()

		var igInfo InstagramAccountInfo
		if err := json.Unmarshal(igBody, &igInfo); err != nil {
			log.Printf("Instagram OAuth: failed to parse IG account: %v", err)
			continue
		}

		account := &InstagramAccount{
			TenantID:           tenantID,
			UserID:             userID,
			Name:               igInfo.Name,
			InstagramAccountID: igInfo.ID,
			Username:           igInfo.Username,
			AccessToken:        page.AccessToken,
			Status:             "active",
		}

		if err := h.service.Create(account); err != nil {
			log.Printf("Instagram OAuth: failed to save account %s: %v", igInfo.Username, err)
			continue
		}

		// Incoming DMs only arrive once the owning Page is subscribed.
		if err := subscribePageWebhook(page.ID, page.AccessToken); err != nil {
			log.Printf("Instagram OAuth: failed to subscribe webhook for page %s (@%s): %v", page.ID, igInfo.Username, err)
		} else {
			log.Printf("Instagram OAuth: subscribed webhook for page %s (@%s)", page.ID, igInfo.Username)
		}

		log.Printf("Instagram OAuth: connected account @%s (%s) for tenant %s", igInfo.Username, igInfo.ID, tenantID)
		account.AccessToken = ""
		connectedAccounts = append(connectedAccounts, account)
	}

	if len(connectedAccounts) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No Instagram Business accounts found. Make sure your Facebook Page is connected to an Instagram Business account.",
		})
	}

	return c.JSON(fiber.Map{
		"accounts": connectedAccounts,
		"message":  fmt.Sprintf("Successfully connected %d Instagram account(s)", len(connectedAccounts)),
	})
}
