package waha

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	DefaultTimeout = 30 * time.Second
)

type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}
}

// Session represents a WAHA session
type Session struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// QRCode represents QR code response
type QRCode struct {
	Value   string `json:"value"`
	Mimetype string `json:"mimetype"`
}

// CreateSessionRequest represents request to create session
type CreateSessionRequest struct {
	Name   string `json:"name"`
	Start  bool   `json:"start"`
	Config *SessionConfig `json:"config,omitempty"`
}

type SessionConfig struct {
	Webhooks []WebhookConfig `json:"webhooks,omitempty"`
}

type WebhookConfig struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
}

// CreateSession creates a new WAHA session
func (c *Client) CreateSession(sessionName string, webhookURL string) (*Session, error) {
	url := fmt.Sprintf("%s/api/sessions", c.BaseURL)

	reqBody := CreateSessionRequest{
		Name:  sessionName,
		Start: true,
		Config: &SessionConfig{
			Webhooks: []WebhookConfig{
				{
					URL: webhookURL,
					Events: []string{
						"message",
						"message.any",
						"message.ack",
						"session.status",
					},
				},
			},
		},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("WAHA API error (status %d): %s", resp.StatusCode, string(body))
	}

	var session Session
	if err := json.Unmarshal(body, &session); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &session, nil
}

// StartSession starts an existing session (for WAHA Core 'default' session)
func (c *Client) StartSession(sessionName string, webhookURL string) (*Session, error) {
	url := fmt.Sprintf("%s/api/sessions/%s/start", c.BaseURL, sessionName)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("WAHA API error (status %d): %s", resp.StatusCode, string(body))
	}

	var session Session
	if err := json.Unmarshal(body, &session); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &session, nil
}

// GetQRCode gets QR code for a session
func (c *Client) GetQRCode(sessionName string) (*QRCode, error) {
	// WAHA Core uses /api/{session}/auth/qr endpoint with format=raw to get the value
	url := fmt.Sprintf("%s/api/%s/auth/qr?format=raw", c.BaseURL, sessionName)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("WAHA API error (status %d): %s", resp.StatusCode, string(body))
	}

	var qr QRCode
	if err := json.Unmarshal(body, &qr); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &qr, nil
}

// GetSession gets session status
func (c *Client) GetSession(sessionName string) (*Session, error) {
	url := fmt.Sprintf("%s/api/sessions/%s", c.BaseURL, sessionName)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("WAHA API error (status %d): %s", resp.StatusCode, string(body))
	}

	var session Session
	if err := json.Unmarshal(body, &session); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &session, nil
}

// DeleteSession deletes a session
func (c *Client) DeleteSession(sessionName string) error {
	url := fmt.Sprintf("%s/api/sessions/%s", c.BaseURL, sessionName)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("WAHA API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// SendTextMessage sends a text message
type SendMessageRequest struct {
	ChatID string `json:"chatId"`
	Text   string `json:"text"`
}

func (c *Client) SendTextMessage(sessionName, chatID, text string) error {
	url := fmt.Sprintf("%s/api/sendText", c.BaseURL)

	reqBody := map[string]interface{}{
		"session": sessionName,
		"chatId":  chatID,
		"text":    text,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("WAHA API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// ProfilePictureResponse represents profile picture response
type ProfilePictureResponse struct {
	ProfilePictureURL string `json:"profilePictureURL"`
}

// ContactInfo represents contact information
type ContactInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	PushName  string `json:"pushname"`
	ShortName string `json:"shortName"`
}

// GetContactInfo gets contact information including name
func (c *Client) GetContactInfo(sessionName, contactID string) (*ContactInfo, error) {
	url := fmt.Sprintf("%s/api/contacts?contactId=%s&session=%s", c.BaseURL, contactID, sessionName)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result ContactInfo
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, nil
	}

	return &result, nil
}

// GetProfilePicture gets contact's profile picture
func (c *Client) GetProfilePicture(sessionName, contactID string) (string, error) {
	url := fmt.Sprintf("%s/api/contacts/profile-picture?contactId=%s&session=%s", c.BaseURL, contactID, sessionName)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", nil // Return empty if no profile picture
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var result ProfilePictureResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", nil
	}

	return result.ProfilePictureURL, nil
}

// SendImageMessage sends an image message
func (c *Client) SendImageMessage(sessionName, chatID, imageURL, caption string) error {
	url := fmt.Sprintf("%s/api/sendImage", c.BaseURL)

	reqBody := map[string]interface{}{
		"session": sessionName,
		"chatId":  chatID,
		"file": map[string]string{
			"url": imageURL,
		},
		"caption": caption,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("X-Api-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("WAHA API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}
