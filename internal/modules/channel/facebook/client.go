package facebook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	GraphAPIURL = "https://graph.facebook.com/v18.0"
)

type Client struct {
	PageAccessToken string
	PageID          string
	HTTPClient      *http.Client
}

func NewClient(pageAccessToken, pageID string) *Client {
	return &Client{
		PageAccessToken: pageAccessToken,
		PageID:          pageID,
		HTTPClient:      &http.Client{Timeout: 30 * time.Second},
	}
}

type SendMessageRequest struct {
	Recipient struct {
		ID string `json:"id"`
	} `json:"recipient"`
	Message struct {
		Text string `json:"text,omitempty"`
	} `json:"message"`
	MessagingType string `json:"messaging_type"`
}

type SendMessageResponse struct {
	RecipientID string `json:"recipient_id"`
	MessageID   string `json:"message_id"`
}

type ErrorResponse struct {
	Error struct {
		Message   string `json:"message"`
		Type      string `json:"type"`
		Code      int    `json:"code"`
		FBTraceID string `json:"fbtrace_id"`
	} `json:"error"`
}

type UserProfile struct {
	ID         string `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Name       string `json:"name"`
	ProfilePic string `json:"profile_pic"`
}

func (c *Client) SendMessage(recipientID, text string) (*SendMessageResponse, error) {
	url := fmt.Sprintf("%s/me/messages?access_token=%s", GraphAPIURL, c.PageAccessToken)

	reqBody := SendMessageRequest{
		MessagingType: "RESPONSE",
	}
	reqBody.Recipient.ID = recipientID
	reqBody.Message.Text = text

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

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
		var errResp ErrorResponse
		json.Unmarshal(body, &errResp)
		return nil, fmt.Errorf("facebook API error: %s (code: %d)", errResp.Error.Message, errResp.Error.Code)
	}

	var result SendMessageResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

type QuickReply struct {
	ContentType string `json:"content_type"`
	Title       string `json:"title"`
	Payload     string `json:"payload"`
}

type SendMessageWithQuickRepliesRequest struct {
	Recipient struct {
		ID string `json:"id"`
	} `json:"recipient"`
	Message struct {
		Text         string       `json:"text"`
		QuickReplies []QuickReply `json:"quick_replies"`
	} `json:"message"`
	MessagingType string `json:"messaging_type"`
}

// SendMessageWithQuickReplies sends a text message with quick reply buttons.
// Messenger allows up to 13 quick replies, title max 20 characters.
func (c *Client) SendMessageWithQuickReplies(recipientID, text string, quickReplies []string) (*SendMessageResponse, error) {
	if len(quickReplies) == 0 {
		return c.SendMessage(recipientID, text)
	}

	url := fmt.Sprintf("%s/me/messages?access_token=%s", GraphAPIURL, c.PageAccessToken)

	reqBody := SendMessageWithQuickRepliesRequest{
		MessagingType: "RESPONSE",
	}
	reqBody.Recipient.ID = recipientID
	reqBody.Message.Text = text
	for i, qr := range quickReplies {
		if i >= 13 {
			break
		}
		title := qr
		titleRunes := []rune(title)
		if len(titleRunes) > 20 {
			title = string(titleRunes[:20])
		}
		reqBody.Message.QuickReplies = append(reqBody.Message.QuickReplies, QuickReply{
			ContentType: "text",
			Title:       title,
			Payload:     qr,
		})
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
		var errResp ErrorResponse
		json.Unmarshal(body, &errResp)
		return nil, fmt.Errorf("facebook API error: %s (code: %d)", errResp.Error.Message, errResp.Error.Code)
	}

	var result SendMessageResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

type SendImageMessageRequest struct {
	Recipient struct {
		ID string `json:"id"`
	} `json:"recipient"`
	Message struct {
		Attachment struct {
			Type    string `json:"type"`
			Payload struct {
				URL        string `json:"url"`
				IsReusable bool   `json:"is_reusable"`
			} `json:"payload"`
		} `json:"attachment"`
	} `json:"message"`
	MessagingType string `json:"messaging_type"`
}

func (c *Client) SendImageMessage(recipientID, imageURL string) (*SendMessageResponse, error) {
	url := fmt.Sprintf("%s/me/messages?access_token=%s", GraphAPIURL, c.PageAccessToken)

	reqBody := SendImageMessageRequest{
		MessagingType: "RESPONSE",
	}
	reqBody.Recipient.ID = recipientID
	reqBody.Message.Attachment.Type = "image"
	reqBody.Message.Attachment.Payload.URL = imageURL
	reqBody.Message.Attachment.Payload.IsReusable = true

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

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
		var errResp ErrorResponse
		json.Unmarshal(body, &errResp)
		return nil, fmt.Errorf("facebook API error: %s (code: %d)", errResp.Error.Message, errResp.Error.Code)
	}

	var result SendMessageResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

type templateButton struct {
	Type  string `json:"type"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

type templateElement struct {
	Title    string           `json:"title"`
	Subtitle string           `json:"subtitle,omitempty"`
	ImageURL string           `json:"image_url,omitempty"`
	Buttons  []templateButton `json:"buttons,omitempty"`
}

type SendGenericTemplateRequest struct {
	Recipient struct {
		ID string `json:"id"`
	} `json:"recipient"`
	Message struct {
		Attachment struct {
			Type    string `json:"type"`
			Payload struct {
				TemplateType string            `json:"template_type"`
				Elements     []templateElement `json:"elements"`
			} `json:"payload"`
		} `json:"attachment"`
	} `json:"message"`
	MessagingType string `json:"messaging_type"`
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

// SendGenericTemplate sends a Messenger "generic template" card: an image with
// a title, an optional subtitle, and an optional web-link button. Used for
// broadcast "pretty card" messages.
func (c *Client) SendGenericTemplate(recipientID, imageURL, title, subtitle, buttonText, buttonURL string) (*SendMessageResponse, error) {
	url := fmt.Sprintf("%s/me/messages?access_token=%s", GraphAPIURL, c.PageAccessToken)

	reqBody := SendGenericTemplateRequest{
		MessagingType: "RESPONSE",
	}
	reqBody.Recipient.ID = recipientID
	reqBody.Message.Attachment.Type = "template"
	reqBody.Message.Attachment.Payload.TemplateType = "generic"

	element := templateElement{
		Title:    truncateRunes(title, 80),
		Subtitle: truncateRunes(subtitle, 80),
		ImageURL: imageURL,
	}
	if buttonText != "" && buttonURL != "" {
		element.Buttons = []templateButton{
			{Type: "web_url", URL: buttonURL, Title: truncateRunes(buttonText, 20)},
		}
	}
	reqBody.Message.Attachment.Payload.Elements = []templateElement{element}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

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
		var errResp ErrorResponse
		json.Unmarshal(body, &errResp)
		return nil, fmt.Errorf("facebook API error: %s (code: %d)", errResp.Error.Message, errResp.Error.Code)
	}

	var result SendMessageResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

func (c *Client) GetUserProfile(userID string) (*UserProfile, error) {
	// First try direct user profile API
	url := fmt.Sprintf("%s/%s?fields=id,first_name,last_name,name,profile_pic&access_token=%s", GraphAPIURL, userID, c.PageAccessToken)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode == http.StatusOK {
		var profile UserProfile
		if err := json.Unmarshal(body, &profile); err == nil && profile.Name != "" {
			return &profile, nil
		}
	}

	// Fallback: Get user info from conversations API
	return c.GetUserProfileFromConversations(userID)
}

func (c *Client) GetUserProfileFromConversations(userID string) (*UserProfile, error) {
	url := fmt.Sprintf("%s/%s/conversations?fields=participants&access_token=%s", GraphAPIURL, c.PageID, c.PageAccessToken)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversations: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get conversations")
	}

	var convResp struct {
		Data []struct {
			Participants struct {
				Data []struct {
					ID    string `json:"id"`
					Name  string `json:"name"`
					Email string `json:"email"`
				} `json:"data"`
			} `json:"participants"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &convResp); err != nil {
		return nil, fmt.Errorf("failed to parse conversations: %w", err)
	}

	// Find the user in participants
	for _, conv := range convResp.Data {
		for _, participant := range conv.Participants.Data {
			if participant.ID == userID {
				return &UserProfile{
					ID:   participant.ID,
					Name: participant.Name,
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("user not found in conversations")
}

type PageInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AccessToken string `json:"access_token"`
}

type PagesResponse struct {
	Data []PageInfo `json:"data"`
}

func GetUserPages(userAccessToken string) ([]PageInfo, error) {
	url := fmt.Sprintf("%s/me/accounts?access_token=%s", GraphAPIURL, userAccessToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get pages: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		json.Unmarshal(body, &errResp)
		return nil, fmt.Errorf("facebook API error: %s", errResp.Error.Message)
	}

	var pagesResp PagesResponse
	if err := json.Unmarshal(body, &pagesResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return pagesResp.Data, nil
}

// --- Get Started Button (Messenger Profile API) ---

// SetGetStartedButton sets the "Get Started" button on the page's Messenger profile.
// Facebook requires this to be set before a persistent menu can be applied.
func (c *Client) SetGetStartedButton(payload string) error {
	url := fmt.Sprintf("%s/me/messenger_profile?access_token=%s", GraphAPIURL, c.PageAccessToken)

	if payload == "" {
		payload = "GET_STARTED"
	}

	body := struct {
		GetStarted struct {
			Payload string `json:"payload"`
		} `json:"get_started"`
	}{}
	body.GetStarted.Payload = payload

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal get_started request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		json.Unmarshal(respBody, &errResp)
		return fmt.Errorf("facebook API error: %s (code: %d)", errResp.Error.Message, errResp.Error.Code)
	}

	return nil
}

// --- Persistent Menu (Messenger Profile API) ---

// PersistentMenuItem represents a single call-to-action in the persistent menu.
// Type is "postback", "web_url", or "nested". For "nested", CallToActions is used.
type PersistentMenuItem struct {
	Type          string               `json:"type"`
	Title         string               `json:"title"`
	Payload       string               `json:"payload,omitempty"`
	URL           string               `json:"url,omitempty"`
	WebviewHeight string               `json:"webview_height_ratio,omitempty"`
	CallToActions []PersistentMenuItem `json:"call_to_actions,omitempty"`
}

// PersistentMenuLocale is one locale entry in the persistent_menu profile field.
type PersistentMenuLocale struct {
	Locale                string               `json:"locale"`
	ComposerInputDisabled bool                 `json:"composer_input_disabled"`
	CallToActions         []PersistentMenuItem `json:"call_to_actions,omitempty"`
}

// SetPersistentMenu applies the persistent menu to the page via the Messenger Profile API.
// The menu is applied for the "default" locale. Passing nil/empty removes the menu.
func (c *Client) SetPersistentMenu(items []PersistentMenuItem) error {
	url := fmt.Sprintf("%s/me/messenger_profile?access_token=%s", GraphAPIURL, c.PageAccessToken)

	body := struct {
		PersistentMenu []PersistentMenuLocale `json:"persistent_menu"`
	}{
		PersistentMenu: []PersistentMenuLocale{
			{
				Locale:                "default",
				ComposerInputDisabled: false,
				CallToActions:         items,
			},
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal persistent menu request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		json.Unmarshal(respBody, &errResp)
		return fmt.Errorf("facebook API error: %s (code: %d)", errResp.Error.Message, errResp.Error.Code)
	}

	return nil
}

// DeletePersistentMenu removes the persistent_menu field from the page's Messenger profile.
func (c *Client) DeletePersistentMenu() error {
	url := fmt.Sprintf("%s/me/messenger_profile?access_token=%s", GraphAPIURL, c.PageAccessToken)

	body := struct {
		Fields []string `json:"fields"`
	}{
		Fields: []string{"persistent_menu"},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal delete request: %w", err)
	}

	req, err := http.NewRequest("DELETE", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		json.Unmarshal(respBody, &errResp)
		return fmt.Errorf("facebook API error: %s (code: %d)", errResp.Error.Message, errResp.Error.Code)
	}

	return nil
}
