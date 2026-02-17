package wasender

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	wasenderAPIBaseURL = "https://www.wasenderapi.com/api"
)

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

type SendMessageRequest struct {
	To   string `json:"to"`
	Text string `json:"text"`
}

type SendMessageResponse struct {
	Success bool `json:"success"`
	Data    struct {
		MsgID  int    `json:"msgId"`
		JID    string `json:"jid"`
		Status string `json:"status"`
	} `json:"data"`
}

type SendImageRequest struct {
	To       string `json:"to"`
	MediaURL string `json:"mediaUrl"`
	Caption  string `json:"caption,omitempty"`
}

func (c *Client) SendTextMessage(to, text string) (*SendMessageResponse, error) {
	req := SendMessageRequest{
		To:   to,
		Text: text,
	}

	return c.doRequest("POST", "/send-message", req)
}

func (c *Client) SendImageMessage(to, imageURL, caption string) (*SendMessageResponse, error) {
	req := SendImageRequest{
		To:       to,
		MediaURL: imageURL,
		Caption:  caption,
	}

	return c.doRequest("POST", "/send-image", req)
}

func (c *Client) doRequest(method, path string, body interface{}) (*SendMessageResponse, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, wasenderAPIBaseURL+path, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("WaSender API error: %d - %s", resp.StatusCode, string(respBody))
	}

	var result SendMessageResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
