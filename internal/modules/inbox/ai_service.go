package inbox

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/sashabaranov/go-openai"
)

type AIService struct {
	client     *openai.Client
	messageRepo *message.Repository
}

func NewAIService(apiKey string, messageRepo *message.Repository) *AIService {
	return &AIService{
		client:     openai.NewClient(apiKey),
		messageRepo: messageRepo,
	}
}

type OrderSummary struct {
	CustomerName    string   `json:"customer_name"`
	PhoneNumber     string   `json:"phone_number"`
	Address         string   `json:"address"`
	Items           []string `json:"items"`
	TotalAmount     float64  `json:"total_amount"`
	PaymentMethod   string   `json:"payment_method"`
	Note            string   `json:"note"`
}

func (s *AIService) SummarizeOrder(ctx context.Context, conversationID string) (string, error) {
	// 1. Fetch recent messages
	messages, err := s.messageRepo.ListByConversationID(conversationID, 50, 0)
	if err != nil {
		return "", err
	}

	if len(messages) == 0 {
		return "ไม่พบข้อความในแชทนี้", nil
	}

	// 2. Format chat history for LLM
	var chatHistory strings.Builder
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		role := "Customer"
		if msg.Sender == "agent" {
			role = "Agent"
		}
		chatHistory.WriteString(fmt.Sprintf("%s: %s\n", role, msg.Content))
	}

	// 3. Prepare Prompt
	prompt := `คุณคือผู้ช่วยจัดการคำสั่งซื้อ อ่านประวัติแชทด้านล่างแล้วสรุปข้อมูลคำสั่งซื้อตาม Schema JSON ที่กำหนดเท่านั้น
ห้ามแต่งข้อมูลมั่ว ถ้าไม่มีข้อมูลให้ใส่เป็นค่าว่าง "" หรือ 0 สำหรับตัวเลข
ห้ามตอบข้อความอื่นนอกจาก JSON

Schema:
{
  "customer_name": "ชื่อลูกค้า",
  "phone_number": "เบอร์โทรศัพท์",
  "address": "ที่อยู่จัดส่ง",
  "items": ["รายการสินค้า 1", "รายการสินค้า 2"],
  "total_amount": 0.0,
  "payment_method": "วิธีชำระเงิน",
  "note": "หมายเหตุเพิ่มเติม"
}

แชท:
` + chatHistory.String()

	// 4. Call OpenAI
	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: openai.GPT4oMini,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			ResponseFormat: &openai.ChatCompletionResponseFormat{
				Type: openai.ChatCompletionResponseFormatTypeJSONObject,
			},
		},
	)

	if err != nil {
		return "", err
	}

	// 5. Format JSON to Readable String for Agent Input
	var summary OrderSummary
	err = json.Unmarshal([]byte(resp.Choices[0].Message.Content), &summary)
	if err != nil {
		return "", err
	}

	return s.formatSummaryForAgent(summary), nil
}

func (s *AIService) formatSummaryForAgent(samy OrderSummary) string {
	var sb strings.Builder
	sb.WriteString("📦 สรุปคำสั่งซื้อจาก AI:\n")
	sb.WriteString(fmt.Sprintf("👤 ชื่อ: %s\n", samy.CustomerName))
	sb.WriteString(fmt.Sprintf("📞 เบอร์: %s\n", samy.PhoneNumber))
	sb.WriteString(fmt.Sprintf("🏠 ที่อยู่: %s\n", samy.Address))
	sb.WriteString("🛒 สินค้า:\n")
	for _, item := range samy.Items {
		sb.WriteString(fmt.Sprintf("  - %s\n", item))
	}
	sb.WriteString(fmt.Sprintf("💰 ยอดรวม: %.2f\n", samy.TotalAmount))
	sb.WriteString(fmt.Sprintf("💳 การชำระเงิน: %s\n", samy.PaymentMethod))
	if samy.Note != "" {
		sb.WriteString(fmt.Sprintf("📝 หมายเหตุ: %s", samy.Note))
	}
	return sb.String()
}
