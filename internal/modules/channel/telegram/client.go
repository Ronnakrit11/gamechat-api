package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
)

const TelegramAPIURL = "https://api.telegram.org/bot"

type Client struct {
	BotToken string
}

func NewClient(botToken string) *Client {
	return &Client{BotToken: botToken}
}

type BotInfo struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

type GetMeResponse struct {
	OK     bool    `json:"ok"`
	Result BotInfo `json:"result"`
}

func (c *Client) GetMe() (*BotInfo, error) {
	url := fmt.Sprintf("%s%s/getMe", TelegramAPIURL, c.BotToken)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result GetMeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if !result.OK {
		return nil, fmt.Errorf("telegram API error: failed to get bot info")
	}

	return &result.Result, nil
}

type SendMessageRequest struct {
	ChatID    int64  `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode,omitempty"`
}

type SendMessageResponse struct {
	OK     bool `json:"ok"`
	Result struct {
		MessageID int `json:"message_id"`
	} `json:"result"`
}

func (c *Client) SendMessage(chatID int64, text string) error {
	url := fmt.Sprintf("%s%s/sendMessage", TelegramAPIURL, c.BotToken)

	reqBody := SendMessageRequest{
		ChatID: chatID,
		Text:   text,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result SendMessageResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	if !result.OK {
		return fmt.Errorf("telegram API error: failed to send message")
	}

	return nil
}

func (c *Client) SendPhoto(chatID int64, photoURL string, caption string) error {
	url := fmt.Sprintf("%s%s/sendPhoto", TelegramAPIURL, c.BotToken)

	reqBody := map[string]interface{}{
		"chat_id": chatID,
		"photo":   photoURL,
	}
	if caption != "" {
		reqBody["caption"] = caption
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	if ok, exists := result["ok"].(bool); !exists || !ok {
		return fmt.Errorf("telegram API error: failed to send photo")
	}

	return nil
}

func (c *Client) SendPhotoFile(chatID int64, fileData []byte, filename string, caption string) error {
	url := fmt.Sprintf("%s%s/sendPhoto", TelegramAPIURL, c.BotToken)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	writer.WriteField("chat_id", fmt.Sprintf("%d", chatID))
	if caption != "" {
		writer.WriteField("caption", caption)
	}

	part, err := writer.CreateFormFile("photo", filepath.Base(filename))
	if err != nil {
		return err
	}
	part.Write(fileData)

	writer.Close()

	resp, err := http.Post(url, writer.FormDataContentType(), body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return err
	}

	if ok, exists := result["ok"].(bool); !exists || !ok {
		return fmt.Errorf("telegram API error: failed to send photo file")
	}

	return nil
}

type SetWebhookRequest struct {
	URL string `json:"url"`
}

func (c *Client) SetWebhook(webhookURL string) error {
	url := fmt.Sprintf("%s%s/setWebhook", TelegramAPIURL, c.BotToken)

	reqBody := SetWebhookRequest{URL: webhookURL}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	if ok, exists := result["ok"].(bool); !exists || !ok {
		return fmt.Errorf("telegram API error: failed to set webhook")
	}

	return nil
}

func (c *Client) DeleteWebhook() error {
	url := fmt.Sprintf("%s%s/deleteWebhook", TelegramAPIURL, c.BotToken)

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

type File struct {
	FileID   string `json:"file_id"`
	FilePath string `json:"file_path"`
}

type GetFileResponse struct {
	OK     bool `json:"ok"`
	Result File `json:"result"`
}

func (c *Client) GetFileURL(fileID string) (string, error) {
	url := fmt.Sprintf("%s%s/getFile?file_id=%s", TelegramAPIURL, c.BotToken, fileID)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result GetFileResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if !result.OK {
		return "", fmt.Errorf("telegram API error: failed to get file")
	}

	fileURL := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", c.BotToken, result.Result.FilePath)
	return fileURL, nil
}

type UserProfilePhotos struct {
	TotalCount int `json:"total_count"`
	Photos     [][]struct {
		FileID string `json:"file_id"`
	} `json:"photos"`
}

type GetUserProfilePhotosResponse struct {
	OK     bool              `json:"ok"`
	Result UserProfilePhotos `json:"result"`
}

func (c *Client) GetUserProfilePhotoURL(userID int64) (string, error) {
	url := fmt.Sprintf("%s%s/getUserProfilePhotos?user_id=%d&limit=1", TelegramAPIURL, c.BotToken, userID)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result GetUserProfilePhotosResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if !result.OK || result.Result.TotalCount == 0 || len(result.Result.Photos) == 0 {
		return "", nil
	}

	fileID := result.Result.Photos[0][0].FileID
	return c.GetFileURL(fileID)
}
