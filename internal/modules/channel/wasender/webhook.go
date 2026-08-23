package wasender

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
	repo          *Repository
	hub           *realtime.Hub
	r2            *storage.R2Storage
	webhookSecret string
}

func NewWebhookHandler(repo *Repository, hub *realtime.Hub, r2 *storage.R2Storage, webhookSecret string) *WebhookHandler {
	return &WebhookHandler{
		repo:          repo,
		hub:           hub,
		r2:            r2,
		webhookSecret: webhookSecret,
	}
}

// WaSender webhook payload structures
type WebhookPayload struct {
	Event     string    `json:"event"`
	Timestamp int64     `json:"timestamp"`
	Data      EventData `json:"data"`
}

type EventData struct {
	Messages MessageData `json:"messages"`
}

type MessageData struct {
	Key         MessageKey `json:"key"`
	MessageBody string     `json:"messageBody"`
	Message     struct {
		Conversation string `json:"conversation"`
	} `json:"message"`
	PushName string `json:"pushName,omitempty"`
}

type MessageKey struct {
	ID              string `json:"id"`
	FromMe          bool   `json:"fromMe"`
	RemoteJID       string `json:"remoteJid"`
	AddressingMode  string `json:"addressingMode"`
	SenderPN        string `json:"senderPn"`
	CleanedSenderPN string `json:"cleanedSenderPn"`
	SenderLID       string `json:"senderLid"`
}

// Handle processes incoming WaSender webhooks
func (h *WebhookHandler) Handle(c *fiber.Ctx) error {
	accountID := c.Params("accountId")
	log.Printf("WaSender webhook received for account: %s", accountID)

	// Verify webhook signature if secret is configured
	if h.webhookSecret != "" {
		signature := c.Get("X-Webhook-Signature")
		if signature != h.webhookSecret {
			log.Printf("WaSender webhook signature mismatch")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid signature",
			})
		}
	}

	// Get WaSender account by ID from URL
	account, err := h.repo.GetByIDWithSecret(accountID)
	if err != nil {
		log.Printf("WaSender account not found for ID: %s, error: %v", accountID, err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Account not found",
		})
	}

	var payload WebhookPayload
	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		log.Printf("Error parsing WaSender webhook: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payload",
		})
	}

	log.Printf("Received WaSender webhook event: %s, payload: %s", payload.Event, string(c.Body()))

	// Only process incoming messages (not from me)
	if payload.Event != "messages.received" && payload.Event != "messages.upsert" {
		log.Printf("Skipping event: %s", payload.Event)
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
	}

	// Skip messages sent by us
	if payload.Data.Messages.Key.FromMe {
		log.Printf("Skipping message from self")
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
	}

	// Extract sender phone number (remove @s.whatsapp.net suffix)
	senderPhone := payload.Data.Messages.Key.CleanedSenderPN
	if senderPhone == "" {
		// Try to extract from remoteJid
		remoteJID := payload.Data.Messages.Key.RemoteJID
		if len(remoteJID) > 0 {
			// Remove @s.whatsapp.net or @lid suffix
			for i, ch := range remoteJID {
				if ch == '@' {
					senderPhone = remoteJID[:i]
					break
				}
			}
		}
	}

	if senderPhone == "" {
		log.Printf("Could not extract sender phone number")
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
	}

	// Get contact name
	contactName := payload.Data.Messages.PushName
	if contactName == "" {
		contactName = senderPhone
	}

	// Get or create conversation
	conversationID, err := h.repo.GetOrCreateConversation(
		account.TenantID,
		senderPhone,
		contactName,
		senderPhone,
		account.ID,
	)
	if err != nil {
		log.Printf("Error getting/creating conversation: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create conversation",
		})
	}

	// Get message content
	content := payload.Data.Messages.MessageBody
	if content == "" {
		content = payload.Data.Messages.Message.Conversation
	}

	if content == "" {
		log.Printf("Empty message content, skipping")
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
	}

	// Save message - timestamp from WaSender is in milliseconds
	message := &Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        content,
		Sender:         "customer",
		Status:         "received",
		CreatedAt:      time.Unix(payload.Timestamp/1000, (payload.Timestamp%1000)*1000000),
	}

	if err := h.repo.CreateMessage(message); err != nil {
		log.Printf("Error saving message: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save message",
		})
	}

	// Update conversation last message
	h.repo.UpdateConversationLastMessage(conversationID, content)

	// Broadcast to WebSocket. Built as an explicit map (rather than
	// marshaling `message` directly) because Message's CreatedAt field is
	// tagged json:"createdAt", but the frontend's realtime handler reads
	// payload.message.timestamp.
	h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "new_message",
		Payload: map[string]interface{}{
			"conversationId": conversationID,
			"message": map[string]interface{}{
				"id":             message.ID,
				"conversationId": message.ConversationID,
				"content":        message.Content,
				"imageUrl":       message.ImageURL,
				"sender":         message.Sender,
				"status":         message.Status,
				"timestamp":      message.CreatedAt,
			},
			"customerName": contactName,
			"customerId":   senderPhone,
		},
	})

	log.Printf("Processed WaSender message from %s: %s", senderPhone, content)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"received": true})
}
