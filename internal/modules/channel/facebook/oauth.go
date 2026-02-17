package facebook

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

const (
	FacebookOAuthURL = "https://www.facebook.com/v21.0/dialog/oauth"
	FacebookTokenURL = "https://graph.facebook.com/v21.0/oauth/access_token"
	FacebookGraphURL = "https://graph.facebook.com/v21.0"
)

type OAuthClient struct {
	AppID       string
	AppSecret   string
	RedirectURI string
	HTTPClient  *http.Client
}

func NewOAuthClient(appID, appSecret, redirectURI string) *OAuthClient {
	return &OAuthClient{
		AppID:       appID,
		AppSecret:   appSecret,
		RedirectURI: redirectURI,
		HTTPClient:  &http.Client{Timeout: 30 * time.Second},
	}
}

// GetAuthURL generates the Facebook OAuth authorization URL
func (c *OAuthClient) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", c.AppID)
	params.Set("redirect_uri", c.RedirectURI)
	params.Set("state", state)
	params.Set("scope", "pages_show_list,pages_messaging,pages_manage_metadata,pages_read_engagement")
	params.Set("response_type", "code")
	params.Set("auth_type", "rerequest")

	return FacebookOAuthURL + "?" + params.Encode()
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// ExchangeCode exchanges the authorization code for an access token
func (c *OAuthClient) ExchangeCode(code string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("client_id", c.AppID)
	params.Set("client_secret", c.AppSecret)
	params.Set("redirect_uri", c.RedirectURI)
	params.Set("code", code)

	resp, err := c.HTTPClient.Get(FacebookTokenURL + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("facebook API error: %s", string(body))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &tokenResp, nil
}

type PageData struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AccessToken string `json:"access_token"`
	Category    string `json:"category"`
}

type PagesListResponse struct {
	Data   []PageData `json:"data"`
	Paging struct {
		Cursors struct {
			Before string `json:"before"`
			After  string `json:"after"`
		} `json:"cursors"`
	} `json:"paging"`
}

// GetUserPages retrieves the list of pages the user manages
func (c *OAuthClient) GetUserPages(userAccessToken string) ([]PageData, error) {
	// Debug: check what permissions were granted
	permURL := fmt.Sprintf("%s/me/permissions?access_token=%s", FacebookGraphURL, userAccessToken)
	if permResp, err := c.HTTPClient.Get(permURL); err == nil {
		defer permResp.Body.Close()
		if permBody, err := io.ReadAll(permResp.Body); err == nil {
			log.Printf("Facebook granted permissions: %s", string(permBody))
		}
	}

	url := fmt.Sprintf("%s/me/accounts?access_token=%s&fields=id,name,access_token,category", FacebookGraphURL, userAccessToken)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get pages: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Log the raw response for debugging
	log.Printf("Facebook GetUserPages response (status %d): %s", resp.StatusCode, string(body))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("facebook API error: %s", string(body))
	}

	var pagesResp PagesListResponse
	if err := json.Unmarshal(body, &pagesResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return pagesResp.Data, nil
}

// SubscribePageWebhook subscribes the page to webhook events
func (c *OAuthClient) SubscribePageWebhook(pageID, pageAccessToken string) error {
	url := fmt.Sprintf("%s/%s/subscribed_apps?access_token=%s&subscribed_fields=messages,messaging_postbacks,messaging_optins", 
		FacebookGraphURL, pageID, pageAccessToken)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to subscribe webhook: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("facebook API error: %s", string(body))
	}

	return nil
}

// GetLongLivedToken exchanges a short-lived token for a long-lived token
func (c *OAuthClient) GetLongLivedToken(shortLivedToken string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("grant_type", "fb_exchange_token")
	params.Set("client_id", c.AppID)
	params.Set("client_secret", c.AppSecret)
	params.Set("fb_exchange_token", shortLivedToken)

	resp, err := c.HTTPClient.Get(FacebookTokenURL + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to get long-lived token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("facebook API error: %s", string(body))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &tokenResp, nil
}
