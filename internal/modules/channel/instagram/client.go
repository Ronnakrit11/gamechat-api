package instagram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxResponseBodyBytes = 1 << 20 // 1 MB

const GraphAPIURL = "https://graph.facebook.com/v21.0"

// InstagramGraphURL serves "Instagram API with Instagram Login" tokens.
const InstagramGraphURL = "https://graph.instagram.com/v21.0"

// baseURLForToken picks the Graph host: Instagram Login user tokens start with "IG",
// Facebook Login page tokens start with "EAA".
func baseURLForToken(token string) string {
	if strings.HasPrefix(token, "IG") {
		return InstagramGraphURL
	}
	return GraphAPIURL
}

type Client struct {
	AccessToken        string
	InstagramAccountID string
	HTTPClient         *http.Client
}

func NewClient(accessToken, instagramAccountID string) *Client {
	return &Client{
		AccessToken:        accessToken,
		InstagramAccountID: instagramAccountID,
		HTTPClient:         &http.Client{Timeout: 30 * time.Second},
	}
}

type UserProfile struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

func (c *Client) GetUserProfile(userID string) (*UserProfile, error) {
	url := fmt.Sprintf("%s/%s?fields=name,username&access_token=%s", baseURLForToken(c.AccessToken), userID, c.AccessToken)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var profile UserProfile
	if err := json.Unmarshal(body, &profile); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &profile, nil
}

type SendMessageRequest struct {
	Recipient struct {
		ID string `json:"id"`
	} `json:"recipient"`
	Message struct {
		Text string `json:"text,omitempty"`
	} `json:"message"`
}

type SendMessageResponse struct {
	RecipientID string `json:"recipient_id"`
	MessageID   string `json:"message_id"`
}

func (c *Client) SendMessage(recipientID, text string) (*SendMessageResponse, error) {
	url := fmt.Sprintf("%s/%s/messages?access_token=%s", baseURLForToken(c.AccessToken), c.InstagramAccountID, c.AccessToken)

	reqBody := SendMessageRequest{}
	reqBody.Recipient.ID = recipientID
	reqBody.Message.Text = text

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.HTTPClient.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var sendResp SendMessageResponse
	if err := json.Unmarshal(body, &sendResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &sendResp, nil
}

// SendMessageWithQuickReplies sends text with up to 13 quick-reply buttons (titles max 20 chars).
func (c *Client) SendMessageWithQuickReplies(recipientID, text string, replies []string) (*SendMessageResponse, error) {
	type quickReply struct {
		ContentType string `json:"content_type"`
		Title       string `json:"title"`
		Payload     string `json:"payload"`
	}
	var qrs []quickReply
	for _, r := range replies {
		title := []rune(r)
		if len(title) > 20 {
			title = title[:20]
		}
		qrs = append(qrs, quickReply{ContentType: "text", Title: string(title), Payload: r})
		if len(qrs) == 13 {
			break
		}
	}
	payload := map[string]interface{}{
		"recipient": map[string]string{"id": recipientID},
		"message":   map[string]interface{}{"text": text, "quick_replies": qrs},
	}
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	url := fmt.Sprintf("%s/%s/messages?access_token=%s", baseURLForToken(c.AccessToken), c.InstagramAccountID, c.AccessToken)
	resp, err := c.HTTPClient.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", string(body))
	}
	var sendResp SendMessageResponse
	if err := json.Unmarshal(body, &sendResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &sendResp, nil
}

// SendImageMessage sends an image attachment by public URL.
func (c *Client) SendImageMessage(recipientID, imageURL string) (*SendMessageResponse, error) {
	url := fmt.Sprintf("%s/%s/messages?access_token=%s", baseURLForToken(c.AccessToken), c.InstagramAccountID, c.AccessToken)
	payload := map[string]interface{}{
		"recipient": map[string]string{"id": recipientID},
		"message": map[string]interface{}{
			"attachment": map[string]interface{}{
				"type":    "image",
				"payload": map[string]string{"url": imageURL},
			},
		},
	}
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	resp, err := c.HTTPClient.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to send image: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", string(body))
	}
	var sendResp SendMessageResponse
	if err := json.Unmarshal(body, &sendResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &sendResp, nil
}

type InstagramAccountInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

func (c *Client) GetAccountInfo() (*InstagramAccountInfo, error) {
	url := fmt.Sprintf("%s/%s?fields=id,username,name&access_token=%s", GraphAPIURL, c.InstagramAccountID, c.AccessToken)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get account info: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var info InstagramAccountInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &info, nil
}
