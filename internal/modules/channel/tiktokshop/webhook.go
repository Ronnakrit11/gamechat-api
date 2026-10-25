package tiktokshop

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type WebhookHandler struct {
	repo *Repository
	hub  *realtime.Hub
	r2   *storage.R2Storage
}

func NewWebhookHandler(repo *Repository, hub *realtime.Hub, r2 *storage.R2Storage) *WebhookHandler {
	return &WebhookHandler{
		repo: repo,
		hub:  hub,
		r2:   r2,
	}
}

// TikTok Shop webhook payload structures
type WebhookPayload struct {
	Type      int             `json:"type"`
	ShopID    string          `json:"shop_id"`
	Timestamp int64           `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

type MessageEventData struct {
	ConversationID string `json:"conversation_id"`
	MessageID      string `json:"message_id"`
	BuyerUserID    string `json:"buyer_user_id"`
	BuyerNickname  string `json:"buyer_nickname"`
	BuyerAvatar    string `json:"buyer_avatar"`
	MessageType    string `json:"message_type"`
	Content        string `json:"content"`
	CreateTime     int64  `json:"create_time"`
}

// Webhook event types
const (
	WebhookTypeMessage = 1
)

func (h *WebhookHandler) Handle(c *fiber.Ctx) error {
	accountID := c.Params("accountId")
	log.Printf("TikTok Shop webhook received for account: %q", accountID)

	var account *TikTokShopAccount
	var err error
	if accountID != "" {
		account, err = h.repo.GetByIDWithSecret(accountID)
	} else {
		// One app-wide webhook URL: identify the seller's account by the shop id in the payload.
		var peek WebhookPayload
		if jerr := json.Unmarshal(c.Body(), &peek); jerr != nil || peek.ShopID == "" {
			log.Printf("TikTok Shop webhook without account id or shop_id: %s", string(c.Body()))
			return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
		}
		account, err = h.repo.GetByShopID(peek.ShopID)
	}
	if err != nil {
		log.Printf("TikTok Shop account not found (id=%q): %v", accountID, err)
		// 200 so TikTok does not keep retrying events for shops we do not serve
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": false})
	}

	// Verify webhook signature
	signature := c.Get("Authorization")
	if account.AppSecret != "" && signature != "" {
		if !VerifyWebhook(account.AppSecret, signature, c.Body()) {
			log.Printf("TikTok Shop webhook signature mismatch")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid signature",
			})
		}
	}

	var payload WebhookPayload
	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		log.Printf("Error parsing TikTok Shop webhook: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payload",
		})
	}

	log.Printf("Received TikTok Shop webhook type: %d, payload: %s", payload.Type, string(c.Body()))

	// Handle message events
	if payload.Type == WebhookTypeMessage {
		return h.handleMessageEvent(c, account, payload.Data)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
}

func (h *WebhookHandler) handleMessageEvent(c *fiber.Ctx, account *TikTokShopAccount, data json.RawMessage) error {
	var msgData MessageEventData
	if err := json.Unmarshal(data, &msgData); err != nil {
		log.Printf("Error parsing message event data: %v", err)
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
	}

	// Get or create conversation
	conversationID, err := h.repo.GetOrCreateConversation(
		account.TenantID,
		msgData.BuyerUserID,
		msgData.BuyerNickname,
		msgData.BuyerAvatar,
		account.ID,
	)
	if err != nil {
		log.Printf("Error getting/creating conversation: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create conversation",
		})
	}

	// Save message
	message := &Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        msgData.Content,
		Sender:         "customer",
		Status:         "received",
		CreatedAt:      time.Unix(msgData.CreateTime, 0),
	}

	if err := h.repo.CreateMessage(message); err != nil {
		log.Printf("Error saving message: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save message",
		})
	}

	// Update conversation last message
	h.repo.UpdateConversationLastMessage(conversationID, msgData.Content)

	// Broadcast to WebSocket
	h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "new_message",
		Payload: map[string]interface{}{
			"conversationId": conversationID,
			"message":        message,
			"customerName":   msgData.BuyerNickname,
			"customerId":     msgData.BuyerUserID,
			"channel":        "tiktokshop",
		},
	})

	log.Printf("Processed TikTok Shop message from %s: %s", msgData.BuyerNickname, msgData.Content)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
}
