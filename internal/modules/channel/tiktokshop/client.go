package tiktokshop

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// TikTok Shop API URLs
	BaseURL    = "https://open-api.tiktokglobalshop.com"
	AuthURL    = "https://services.tiktokshop.com/open/authorize"
	TokenURL   = "https://auth.tiktok-shops.com/api/v2/token/get"
	RefreshURL = "https://auth.tiktok-shops.com/api/v2/token/refresh"
	APIVersion = "202309"
)

type Client struct {
	AppKey      string
	AppSecret   string
	AccessToken string
	ShopCipher  string
	HTTPClient  *http.Client
}

func NewClient(appKey, appSecret, accessToken, shopCipher string) *Client {
	return &Client{
		AppKey:      appKey,
		AppSecret:   appSecret,
		AccessToken: accessToken,
		ShopCipher:  shopCipher,
		HTTPClient:  &http.Client{Timeout: 30 * time.Second},
	}
}

// GetAuthURL generates the OAuth authorization URL for TikTok Shop
func (c *Client) GetAuthURL(redirectURI, state string) string {
	params := url.Values{}
	params.Set("app_key", c.AppKey)
	params.Set("redirect_uri", redirectURI)
	params.Set("state", state)

	return AuthURL + "?" + params.Encode()
}

// GetAuthURLForService builds the seller authorization link of a Partner Center service
// (https://services.tiktokshop.com/open/authorize?service_id=...). The redirect URL is the one
// registered on the service, so sellers only log in to Seller Center and approve.
func GetAuthURLForService(serviceID, state string) string {
	params := url.Values{}
	params.Set("service_id", serviceID)
	params.Set("state", state)
	return AuthURL + "?" + params.Encode()
}

// ExchangeCodeForToken exchanges authorization code for access token
func (c *Client) ExchangeCodeForToken(code string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("app_key", c.AppKey)
	params.Set("app_secret", c.AppSecret)
	params.Set("auth_code", code)
	params.Set("grant_type", "authorized_code")

	resp, err := c.HTTPClient.Get(TokenURL + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Code    int           `json:"code"`
		Message string        `json:"message"`
		Data    TokenResponse `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("TikTok API error: %s", result.Message)
	}

	return &result.Data, nil
}

// RefreshAccessToken refreshes the access token using refresh token
func (c *Client) RefreshAccessToken(refreshToken string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("app_key", c.AppKey)
	params.Set("app_secret", c.AppSecret)
	params.Set("refresh_token", refreshToken)
	params.Set("grant_type", "refresh_token")

	resp, err := c.HTTPClient.Get(RefreshURL + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Code    int           `json:"code"`
		Message string        `json:"message"`
		Data    TokenResponse `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("TikTok API error: %s", result.Message)
	}

	return &result.Data, nil
}

// GetAuthorizedShops gets the list of authorized shops
func (c *Client) GetAuthorizedShops() ([]Shop, error) {
	endpoint := "/authorization/202309/shops"

	resp, err := c.makeRequest("GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Shops []Shop `json:"shops"`
		} `json:"data"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("TikTok API error: %s", result.Message)
	}

	return result.Data.Shops, nil
}

// SendMessage sends a message to a customer
func (c *Client) SendMessage(conversationID, content string) error {
	endpoint := "/customer_service/202309/conversations/" + conversationID + "/messages"

	payload := map[string]interface{}{
		"type": "TEXT",
		"content": map[string]string{
			"text": content,
		},
	}

	body, _ := json.Marshal(payload)
	_, err := c.makeRequest("POST", endpoint, nil, body)
	return err
}

// GetConversations gets the list of customer service conversations
func (c *Client) GetConversations(pageSize int, pageToken string) (*ConversationsResponse, error) {
	endpoint := "/customer_service/202309/conversations"

	query := map[string]string{
		"page_size": strconv.Itoa(pageSize),
	}
	if pageToken != "" {
		query["page_token"] = pageToken
	}

	resp, err := c.makeRequest("GET", endpoint, query, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Code    int                   `json:"code"`
		Message string                `json:"message"`
		Data    ConversationsResponse `json:"data"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("TikTok API error: %s", result.Message)
	}

	return &result.Data, nil
}

// GetMessages gets messages from a conversation
func (c *Client) GetMessages(conversationID string, pageSize int, pageToken string) (*MessagesResponse, error) {
	endpoint := "/customer_service/202309/conversations/" + conversationID + "/messages"

	query := map[string]string{
		"page_size": strconv.Itoa(pageSize),
	}
	if pageToken != "" {
		query["page_token"] = pageToken
	}

	resp, err := c.makeRequest("GET", endpoint, query, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Code    int              `json:"code"`
		Message string           `json:"message"`
		Data    MessagesResponse `json:"data"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("TikTok API error: %s", result.Message)
	}

	return &result.Data, nil
}

func (c *Client) makeRequest(method, endpoint string, query map[string]string, body []byte) ([]byte, error) {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	// Build query parameters
	params := url.Values{}
	params.Set("app_key", c.AppKey)
	params.Set("timestamp", timestamp)
	if c.ShopCipher != "" {
		params.Set("shop_cipher", c.ShopCipher)
	}
	for k, v := range query {
		params.Set(k, v)
	}

	// Generate signature
	sign := c.generateSignature(endpoint, params, body)
	params.Set("sign", sign)
	params.Set("access_token", c.AccessToken)

	// Build URL
	reqURL := BaseURL + endpoint + "?" + params.Encode()

	var req *http.Request
	var err error

	if method == "POST" {
		req, err = http.NewRequest(method, reqURL, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, err = http.NewRequest(method, reqURL, nil)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (c *Client) generateSignature(path string, params url.Values, body []byte) string {
	// Sort parameters
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" && k != "access_token" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// Build string to sign
	var sb strings.Builder
	sb.WriteString(c.AppSecret)
	sb.WriteString(path)
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString(params.Get(k))
	}
	if len(body) > 0 {
		sb.Write(body)
	}
	sb.WriteString(c.AppSecret)

	// Calculate HMAC-SHA256
	h := hmac.New(sha256.New, []byte(c.AppSecret))
	h.Write([]byte(sb.String()))
	return hex.EncodeToString(h.Sum(nil))
}

// VerifyWebhook verifies the webhook signature
func VerifyWebhook(appSecret, signature string, body []byte) bool {
	h := hmac.New(sha256.New, []byte(appSecret))
	h.Write(body)
	expected := hex.EncodeToString(h.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}

// Response types
type TokenResponse struct {
	AccessToken          string `json:"access_token"`
	AccessTokenExpireIn  int64  `json:"access_token_expire_in"`
	RefreshToken         string `json:"refresh_token"`
	RefreshTokenExpireIn int64  `json:"refresh_token_expire_in"`
	OpenID               string `json:"open_id"`
	SellerName           string `json:"seller_name"`
	SellerBaseRegion     string `json:"seller_base_region"`
}

type Shop struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Region     string `json:"region"`
	Cipher     string `json:"cipher"`
	Code       string `json:"code"`
	SellerType string `json:"seller_type"`
}

type ConversationsResponse struct {
	Conversations []TikTokConversation `json:"conversations"`
	NextPageToken string               `json:"next_page_token"`
}

type TikTokConversation struct {
	ConversationID  string `json:"conversation_id"`
	BuyerUserID     string `json:"buyer_user_id"`
	BuyerNickname   string `json:"buyer_nickname"`
	BuyerAvatar     string `json:"buyer_avatar"`
	LastMessageTime int64  `json:"last_message_time"`
}

type MessagesResponse struct {
	Messages      []TikTokMessage `json:"messages"`
	NextPageToken string          `json:"next_page_token"`
}

type TikTokMessage struct {
	MessageID  string `json:"message_id"`
	Type       string `json:"type"`
	Content    string `json:"content"`
	SenderType string `json:"sender_type"`
	CreateTime int64  `json:"create_time"`
}
