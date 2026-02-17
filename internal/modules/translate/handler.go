package translate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

type TranslateRequest struct {
	Text       string `json:"text"`
	TargetLang string `json:"targetLang"`
}

type TranslateResponse struct {
	TranslatedText string `json:"translatedText"`
}

type OpenAIRequest struct {
	Model    string          `json:"model"`
	Messages []OpenAIMessage `json:"messages"`
}

type OpenAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (h *Handler) Translate(c *fiber.Ctx) error {
	var req TranslateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Text == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Text is required",
		})
	}

	// Default to Thai if not specified
	targetLang := req.TargetLang
	if targetLang == "" {
		targetLang = "th"
	}

	// Get language name
	langName := "Thai"
	switch targetLang {
	case "th":
		langName = "Thai"
	case "en":
		langName = "English"
	case "zh":
		langName = "Chinese"
	case "ja":
		langName = "Japanese"
	case "ko":
		langName = "Korean"
	case "ne":
		langName = "Nepali"
	case "my":
		langName = "Myanmar (Burmese)"
	case "km":
		langName = "Khmer (Cambodian)"
	case "lo":
		langName = "Lao"
	case "vi":
		langName = "Vietnamese"
	}

	// Use OpenAI for translation
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "OpenAI API key not configured",
		})
	}

	openAIReq := OpenAIRequest{
		Model: "gpt-4o-mini",
		Messages: []OpenAIMessage{
			{
				Role:    "system",
				Content: fmt.Sprintf("You are a professional translator for an e-commerce customer service chat. Translate the following customer message to %s accurately. Consider the context is online shopping/ordering products. Only respond with the translated text, nothing else. Do not add explanations.", langName),
			},
			{
				Role:    "user",
				Content: req.Text,
			},
		},
	}

	jsonBody, err := json.Marshal(openAIReq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create request",
		})
	}

	httpReq, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create request",
		})
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to call translation API",
		})
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to read response",
		})
	}

	var openAIResp OpenAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to parse response",
		})
	}

	if len(openAIResp.Choices) == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No translation result",
		})
	}

	translatedText := openAIResp.Choices[0].Message.Content

	return c.JSON(TranslateResponse{
		TranslatedText: translatedText,
	})
}
