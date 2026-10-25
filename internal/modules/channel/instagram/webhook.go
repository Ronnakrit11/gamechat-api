package instagram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type WebhookHandler struct {
	repo *Repository
	hub  *realtime.Hub
	r2   *storage.R2Storage

	slipHook SlipHookFunc

	greetingFlow GreetingFlowFunc
	greetingSend GreetingSendFunc
}

// GreetingFlowFunc matches an incoming message against the account's greeting flow.
type GreetingFlowFunc func(accountID, senderID, conversationID, messageText string) bool

// GreetingSendFunc sends the greeting for new conversations (cooldown checked internally).
type GreetingSendFunc func(accountID, senderID, conversationID string) error

func (h *WebhookHandler) SetGreetingHooks(flowFn GreetingFlowFunc, sendFn GreetingSendFunc) {
	h.greetingFlow = flowFn
	h.greetingSend = sendFn
}

// SlipHookFunc verifies an image as a payment slip; true when it answered the customer.
type SlipHookFunc func(accountID, senderID, conversationID, imageURL string) bool

func (h *WebhookHandler) SetSlipHook(fn SlipHookFunc) { h.slipHook = fn }

func NewWebhookHandler(repo *Repository, hub *realtime.Hub, r2 *storage.R2Storage) *WebhookHandler {
	return &WebhookHandler{
		repo: repo,
		hub:  hub,
		r2:   r2,
	}
}

type WebhookEvent struct {
	Object string `json:"object"`
	Entry  []struct {
		ID        string `json:"id"`
		Time      int64  `json:"time"`
		Messaging []struct {
			Sender struct {
				ID string `json:"id"`
			} `json:"sender"`
			Recipient struct {
				ID string `json:"id"`
			} `json:"recipient"`
			Timestamp int64 `json:"timestamp"`
			Message   *struct {
				Mid         string `json:"mid"`
				Text        string `json:"text"`
				Attachments []struct {
					Type    string `json:"type"`
					Payload struct {
						URL string `json:"url"`
					} `json:"payload"`
				} `json:"attachments"`
			} `json:"message,omitempty"`
		} `json:"messaging"`
	} `json:"entry"`
}

func (h *WebhookHandler) Handle(c *fiber.Ctx) error {
	// Handle verification
	if c.Method() == "GET" {
		return h.Verify(c)
	}

	if !validSignature(c.Body(), c.Get("X-Hub-Signature-256")) {
		log.Printf("Instagram webhook: X-Hub-Signature-256 does not match INSTAGRAM_APP_SECRET")
		if os.Getenv("INSTAGRAM_WEBHOOK_STRICT") == "true" {
			return c.SendStatus(fiber.StatusForbidden)
		}
	}

	// Handle webhook event
	var event WebhookEvent
	if err := json.Unmarshal(c.Body(), &event); err != nil {
		log.Printf("Instagram webhook: failed to parse event: %v", err)
		return c.SendStatus(fiber.StatusBadRequest)
	}

	log.Printf("Instagram webhook: received event for object: %s, body: %s", event.Object, string(c.Body()))

	// Instagram events can arrive tagged "instagram" or, when routed through the Page, "page".
	if event.Object != "instagram" && event.Object != "page" {
		return c.SendStatus(fiber.StatusOK)
	}

	for _, entry := range event.Entry {
		for _, messaging := range entry.Messaging {
			if messaging.Message != nil {
				h.handleMessage(entry.ID, messaging)
			}
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

func (h *WebhookHandler) handleMessage(instagramAccountID string, messaging struct {
	Sender struct {
		ID string `json:"id"`
	} `json:"sender"`
	Recipient struct {
		ID string `json:"id"`
	} `json:"recipient"`
	Timestamp int64 `json:"timestamp"`
	Message   *struct {
		Mid         string `json:"mid"`
		Text        string `json:"text"`
		Attachments []struct {
			Type    string `json:"type"`
			Payload struct {
				URL string `json:"url"`
			} `json:"payload"`
		} `json:"attachments"`
	} `json:"message,omitempty"`
}) {
	senderID := messaging.Sender.ID
	recipientID := messaging.Recipient.ID

	// Skip if sender is the Instagram account (outgoing message)
	if senderID == instagramAccountID {
		return
	}

	// Get Instagram account
	account, err := h.repo.GetByInstagramAccountID(recipientID)
	if err != nil {
		log.Printf("Instagram webhook: account not found for %s: %v", recipientID, err)
		return
	}

	// Get user profile
	client := NewClient(account.AccessToken, account.InstagramAccountID)
	profile, err := client.GetUserProfile(senderID)
	customerName := senderID
	if err == nil && profile.Username != "" {
		customerName = profile.Username
		if profile.Name != "" {
			customerName = profile.Name
		}
	}

	// Get or create conversation
	conv, err := h.repo.GetOrCreateConversation(account.ID, senderID, customerName, account.TenantID)
	if err != nil {
		log.Printf("Instagram webhook: failed to get/create conversation: %v", err)
		return
	}

	content := messaging.Message.Text
	var imageURL string
	for _, a := range messaging.Message.Attachments {
		if a.Type == "image" && a.Payload.URL != "" {
			imageURL = a.Payload.URL
			if content == "" {
				content = "[Image]"
			}
			break
		}
	}
	if content == "" {
		return
	}

	// Save message
	msg := &Message{
		ConversationID: conv.ID,
		Sender:         "customer",
		Content:        content,
		ImageURL:       imageURL,
		Timestamp:      time.Unix(messaging.Timestamp/1000, 0),
		Status:         "delivered",
	}

	if err := h.repo.SaveMessage(msg); err != nil {
		log.Printf("Instagram webhook: failed to save message: %v", err)
		return
	}

	// Update last message
	if err := h.repo.UpdateLastMessage(conv.ID, content); err != nil {
		log.Printf("Instagram webhook: failed to update last message: %v", err)
	}

	// Broadcast via WebSocket
	if h.hub != nil {
		h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
			Type: "new_message",
			Payload: map[string]interface{}{
				"conversationId": conv.ID,
				"message": map[string]interface{}{
					"id":        msg.ID,
					"sender":    msg.Sender,
					"content":   msg.Content,
					"timestamp": msg.Timestamp,
					"status":    msg.Status,
				},
				"conversation": map[string]interface{}{
					"id":                 conv.ID,
					"customerId":         conv.CustomerID,
					"customerName":       customerName,
					"instagramAccountId": account.ID,
					"platform":           "instagram",
					"lastMessage":        content,
					"lastMessageAt":      msg.Timestamp,
				},
			},
		})
	}

	// Booking-flow slip image, flow reply, or greeting (same order as the other channels)
	flowHandled := false
	if h.slipHook != nil && imageURL != "" {
		flowHandled = h.slipHook(account.ID, senderID, conv.ID, imageURL)
	}
	if !flowHandled && h.greetingFlow != nil && imageURL == "" && content != "" {
		flowHandled = h.greetingFlow(account.ID, senderID, conv.ID, content)
	}
	if !flowHandled && h.greetingSend != nil {
		go func() {
			if err := h.greetingSend(account.ID, senderID, conv.ID); err != nil {
				log.Printf("[Greeting] Failed to send Instagram greeting for conversation %s: %v", conv.ID, err)
			}
		}()
	}

	log.Printf("Instagram webhook: processed message from %s in conversation %s", senderID, conv.ID)
}

func (h *WebhookHandler) Verify(c *fiber.Ctx) error {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	verifyToken := "nooknew"

	if mode == "subscribe" && token == verifyToken {
		log.Printf("Instagram webhook verified successfully")
		return c.SendString(challenge)
	}

	log.Printf("Instagram webhook verification failed: mode=%s, token=%s", mode, token)
	return c.Status(fiber.StatusForbidden).SendString("Verification failed")
}

// validSignature checks Meta's HMAC of the raw body. It returns true when no secret is configured
// or no signature header is present, so a missing/mistyped secret never silently drops messages;
// set INSTAGRAM_WEBHOOK_STRICT=true to reject mismatches.
func validSignature(body []byte, header string) bool {
	secret := os.Getenv("INSTAGRAM_APP_SECRET")
	if secret == "" || header == "" {
		return true
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(header))
}
