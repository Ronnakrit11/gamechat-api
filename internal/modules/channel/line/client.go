package line

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	lineAPIBaseURL = "https://api.line.me/v2/bot"
)

type Client struct {
	accessToken string
	httpClient  *http.Client
}

func NewClient(accessToken string) *Client {
	return &Client{
		accessToken: accessToken,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
	}
}

type PushMessageRequest struct {
	To       string        `json:"to"`
	Messages []LineMessage `json:"messages"`
}

type ReplyMessageRequest struct {
	ReplyToken string        `json:"replyToken"`
	Messages   []LineMessage `json:"messages"`
}

type LineMessage struct {
	Type               string          `json:"type"`
	Text               string          `json:"text,omitempty"`
	OriginalContentURL string          `json:"originalContentUrl,omitempty"`
	PreviewImageURL    string          `json:"previewImageUrl,omitempty"`
	QuickReply         *LineQuickReply `json:"quickReply,omitempty"`
}

type LineQuickReply struct {
	Items []LineQuickReplyItem `json:"items"`
}

type LineQuickReplyItem struct {
	Type   string               `json:"type"`
	Action LineQuickReplyAction `json:"action"`
}

type LineQuickReplyAction struct {
	Type  string `json:"type"`
	Label string `json:"label"`
	Text  string `json:"text,omitempty"`
}

func (c *Client) PushMessage(to, text string) error {
	req := PushMessageRequest{
		To: to,
		Messages: []LineMessage{
			{Type: "text", Text: text},
		},
	}

	return c.doRequest("POST", "/message/push", req)
}

func (c *Client) ReplyMessage(replyToken, text string) error {
	req := ReplyMessageRequest{
		ReplyToken: replyToken,
		Messages: []LineMessage{
			{Type: "text", Text: text},
		},
	}

	return c.doRequest("POST", "/message/reply", req)
}

// PushMessageWithQuickReply sends a text message with quick reply buttons
func (c *Client) PushMessageWithQuickReply(to, text string, quickReplies []string) error {
	items := make([]LineQuickReplyItem, 0, len(quickReplies))
	for _, label := range quickReplies {
		items = append(items, LineQuickReplyItem{
			Type: "action",
			Action: LineQuickReplyAction{
				Type:  "message",
				Label: label,
				Text:  label,
			},
		})
	}

	req := PushMessageRequest{
		To: to,
		Messages: []LineMessage{
			{
				Type: "text",
				Text: text,
				QuickReply: &LineQuickReply{
					Items: items,
				},
			},
		},
	}

	return c.doRequest("POST", "/message/push", req)
}

// ImagemapArea defines a clickable area on an imagemap
type ImagemapArea struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ImagemapAction defines an action for an imagemap area
type ImagemapAction struct {
	Type  string       `json:"type"`
	Text  string       `json:"text,omitempty"`
	Area  ImagemapArea `json:"area"`
	Label string       `json:"label,omitempty"`
}

// ImagemapSize defines the base size of an imagemap
type ImagemapSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ImagemapMessage is the LINE imagemap message format
type ImagemapMessage struct {
	Type        string           `json:"type"`
	BaseURL     string           `json:"baseUrl"`
	AltText     string           `json:"altText"`
	MessageText string           `json:"messageText,omitempty"`
	BaseSize    ImagemapSize     `json:"baseSize"`
	Actions     []ImagemapAction `json:"actions"`
}

// PushImagemapMessage sends an imagemap as a Flex Message with image + action buttons.
// This approach supports single image URLs (no need for multi-resolution baseUrl).
func (c *Client) PushImagemapMessage(to string, imgmap *ImagemapMessage) error {
	// Build action buttons from imagemap actions
	buttons := []interface{}{}
	for _, action := range imgmap.Actions {
		buttons = append(buttons, map[string]interface{}{
			"type":   "button",
			"style":  "primary",
			"height": "sm",
			"action": map[string]interface{}{
				"type":  "message",
				"label": truncateLabel(action.Text),
				"text":  action.Text,
			},
			"margin": "sm",
		})
	}

	// Build body contents: optional text + buttons
	bodyContents := []interface{}{}

	// Add message text above buttons if provided
	if imgmap.MessageText != "" {
		bodyContents = append(bodyContents, map[string]interface{}{
			"type":   "text",
			"text":   imgmap.MessageText,
			"wrap":   true,
			"size":   "sm",
			"color":  "#333333",
			"margin": "md",
		})
	}

	// Add buttons
	bodyContents = append(bodyContents, buttons...)

	// Flex Message: optional text + image (if provided) + buttons below
	flexBody := map[string]interface{}{
		"type": "bubble",
		"size": "mega",
		"body": map[string]interface{}{
			"type":     "box",
			"layout":   "vertical",
			"spacing":  "sm",
			"contents": bodyContents,
		},
	}

	// Only add hero image if BaseURL is provided
	if imgmap.BaseURL != "" {
		flexBody["hero"] = map[string]interface{}{
			"type":        "image",
			"url":         imgmap.BaseURL,
			"size":        "full",
			"aspectRatio": "1:1",
			"aspectMode":  "cover",
		}
	}

	msg := map[string]interface{}{
		"type":     "flex",
		"altText":  imgmap.AltText,
		"contents": flexBody,
	}

	body := map[string]interface{}{
		"to":       to,
		"messages": []interface{}{msg},
	}
	return c.doRequest("POST", "/message/push", body)
}

// truncateLabel truncates a string to 20 chars for LINE button labels
func truncateLabel(s string) string {
	runes := []rune(s)
	if len(runes) > 20 {
		return string(runes[:20])
	}
	return s
}

func (c *Client) PushImageMessage(to, imageURL string) error {
	req := PushMessageRequest{
		To: to,
		Messages: []LineMessage{
			{
				Type:               "image",
				OriginalContentURL: imageURL,
				PreviewImageURL:    imageURL,
			},
		},
	}

	return c.doRequest("POST", "/message/push", req)
}

func (c *Client) GetProfile(userID string) (*UserProfile, error) {
	url := fmt.Sprintf("%s/profile/%s", lineAPIBaseURL, userID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LINE API error: %d", resp.StatusCode)
	}

	var profile UserProfile
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, err
	}

	return &profile, nil
}

type UserProfile struct {
	UserID        string `json:"userId"`
	DisplayName   string `json:"displayName"`
	PictureURL    string `json:"pictureUrl"`
	StatusMessage string `json:"statusMessage"`
}

type GroupSummary struct {
	GroupID    string `json:"groupId"`
	GroupName  string `json:"groupName"`
	PictureURL string `json:"pictureUrl"`
}

// GetGroupMemberProfile gets the profile of a member in a LINE group
func (c *Client) GetGroupMemberProfile(groupID, userID string) (*UserProfile, error) {
	url := fmt.Sprintf("%s/group/%s/member/%s", lineAPIBaseURL, groupID, userID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LINE API error: %d", resp.StatusCode)
	}

	var profile UserProfile
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, err
	}

	return &profile, nil
}

// GetGroupSummary gets the summary of a LINE group
func (c *Client) GetGroupSummary(groupID string) (*GroupSummary, error) {
	url := lineAPIBaseURL + "/group/" + groupID + "/summary"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LINE API error: %d", resp.StatusCode)
	}

	var summary GroupSummary
	if err := json.NewDecoder(resp.Body).Decode(&summary); err != nil {
		return nil, err
	}

	return &summary, nil
}

type LoadingAnimationRequest struct {
	ChatID         string `json:"chatId"`
	LoadingSeconds int    `json:"loadingSeconds,omitempty"`
}

// ShowLoadingAnimation displays a typing indicator to the user
// loadingSeconds can be 5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55, or 60 (default: 20)
func (c *Client) ShowLoadingAnimation(chatID string, loadingSeconds int) error {
	if loadingSeconds == 0 {
		loadingSeconds = 5 // Default to 5 seconds for typing indicator
	}

	req := LoadingAnimationRequest{
		ChatID:         chatID,
		LoadingSeconds: loadingSeconds,
	}

	return c.doRequest("POST", "/chat/loading/start", req)
}

// PushFlexMessage sends a Flex Message to a user
func (c *Client) PushFlexMessage(to, altText string, contents map[string]interface{}) error {
	body := map[string]interface{}{
		"to": to,
		"messages": []interface{}{
			map[string]interface{}{
				"type":     "flex",
				"altText":  altText,
				"contents": contents,
			},
		},
	}
	return c.doRequest("POST", "/message/push", body)
}

func (c *Client) doRequest(method, path string, body interface{}) error {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(method, lineAPIBaseURL+path, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("LINE API error: %d %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}

	return nil
}

type WebhookEndpointRequest struct {
	Endpoint string `json:"endpoint"`
}

// SetWebhookURL sets the webhook URL for the LINE channel automatically
func (c *Client) SetWebhookURL(webhookURL string) error {
	reqBody := WebhookEndpointRequest{
		Endpoint: webhookURL,
	}

	return c.doRequest("PUT", "/channel/webhook/endpoint", reqBody)
}

// ValidateCredentials validates the access token by getting bot info
func (c *Client) ValidateCredentials() (*BotInfo, error) {
	url := lineAPIBaseURL + "/info"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("invalid credentials: status %d", resp.StatusCode)
	}

	var info BotInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	return &info, nil
}

type BotInfo struct {
	UserID         string `json:"userId"`
	BasicID        string `json:"basicId"`
	DisplayName    string `json:"displayName"`
	PictureURL     string `json:"pictureUrl"`
	ChatMode       string `json:"chatMode"`
	MarkAsReadMode string `json:"markAsReadMode"`
}

// MessageQuota represents the LINE messaging quota information
type MessageQuota struct {
	Type  string `json:"type"`  // "none", "limited", "limited_extra"
	Value int64  `json:"value"` // Total quota (-1 if unlimited)
}

// MessageQuotaConsumption represents the used quota for the current month
type MessageQuotaConsumption struct {
	TotalUsage int64 `json:"totalUsage"` // Number of messages sent this month
}

// GetMessageQuota retrieves the message quota for the LINE account
func (c *Client) GetMessageQuota() (*MessageQuota, error) {
	url := lineAPIBaseURL + "/message/quota"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LINE API error: %d", resp.StatusCode)
	}

	var quota MessageQuota
	if err := json.NewDecoder(resp.Body).Decode(&quota); err != nil {
		return nil, err
	}

	return &quota, nil
}

// GetMessageQuotaConsumption retrieves the number of messages sent this month
func (c *Client) GetMessageQuotaConsumption() (*MessageQuotaConsumption, error) {
	url := lineAPIBaseURL + "/message/quota/consumption"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LINE API error: %d", resp.StatusCode)
	}

	var consumption MessageQuotaConsumption
	if err := json.NewDecoder(resp.Body).Decode(&consumption); err != nil {
		return nil, err
	}

	return &consumption, nil
}
