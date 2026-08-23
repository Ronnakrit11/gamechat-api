package whatsapp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// BotAutoReplyFunc is invoked after saving an incoming customer message, to run
// keyword/AI auto-reply if enabled for the conversation.
type BotAutoReplyFunc func(conversationID, tenantID, customerMessage string)

// GreetingFlowFunc checks if the incoming message matches a greeting flow trigger.
// accountID is the internal whatsapp_accounts.id. Returns true if the flow handled the message.
type GreetingFlowFunc func(accountID, customerID, conversationID, messageText string) bool

// GreetingSendFunc sends the greeting message for new conversations (cooldown checked internally).
type GreetingSendFunc func(accountID, customerID, conversationID string) error

// FollowUpAutoEnrollFunc enrolls a conversation into the default follow-up flow for the channel account.
type FollowUpAutoEnrollFunc func(conversationID, channelType, accountID string)

type WebhookHandler struct {
	repo               *Repository
	hub                *realtime.Hub
	r2                 *storage.R2Storage
	verifyToken        string
	botAutoReply       BotAutoReplyFunc
	greetingFlow       GreetingFlowFunc
	greetingSend       GreetingSendFunc
	followUpAutoEnroll FollowUpAutoEnrollFunc
}

func NewWebhookHandler(repo *Repository, hub *realtime.Hub, r2 *storage.R2Storage, verifyToken string) *WebhookHandler {
	return &WebhookHandler{
		repo:        repo,
		hub:         hub,
		r2:          r2,
		verifyToken: verifyToken,
	}
}

func (h *WebhookHandler) SetBotAutoReply(fn BotAutoReplyFunc) {
	h.botAutoReply = fn
}

func (h *WebhookHandler) SetGreetingHooks(flowFn GreetingFlowFunc, sendFn GreetingSendFunc) {
	h.greetingFlow = flowFn
	h.greetingSend = sendFn
}

func (h *WebhookHandler) SetFollowUpAutoEnroll(fn FollowUpAutoEnrollFunc) {
	h.followUpAutoEnroll = fn
}

// WhatsApp webhook payload structures
type WebhookPayload struct {
	Object string  `json:"object"`
	Entry  []Entry `json:"entry"`
}

type Entry struct {
	ID      string   `json:"id"`
	Changes []Change `json:"changes"`
}

type Change struct {
	Value ChangeValue `json:"value"`
	Field string      `json:"field"`
}

type ChangeValue struct {
	MessagingProduct string            `json:"messaging_product"`
	Metadata         Metadata          `json:"metadata"`
	Contacts         []Contact         `json:"contacts,omitempty"`
	Messages         []IncomingMessage `json:"messages,omitempty"`
	Statuses         []Status          `json:"statuses,omitempty"`
}

type Metadata struct {
	DisplayPhoneNumber string `json:"display_phone_number"`
	PhoneNumberID      string `json:"phone_number_id"`
}

type Contact struct {
	Profile struct {
		Name string `json:"name"`
	} `json:"profile"`
	WaID string `json:"wa_id"`
}

type IncomingMessage struct {
	From      string        `json:"from"`
	ID        string        `json:"id"`
	Timestamp string        `json:"timestamp"`
	Type      string        `json:"type"`
	Text      *TextMessage  `json:"text,omitempty"`
	Image     *ImageMessage `json:"image,omitempty"`
}

type TextMessage struct {
	Body string `json:"body"`
}

type ImageMessage struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	SHA256   string `json:"sha256"`
	Caption  string `json:"caption,omitempty"`
}

type Status struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Timestamp   string `json:"timestamp"`
	RecipientID string `json:"recipient_id"`
}

// Handle processes incoming WhatsApp webhooks
func (h *WebhookHandler) Handle(c *fiber.Ctx) error {
	// Handle webhook verification (GET request)
	if c.Method() == "GET" {
		return h.handleVerification(c)
	}

	// Handle incoming messages (POST request)
	return h.handleMessage(c)
}

func (h *WebhookHandler) handleVerification(c *fiber.Ctx) error {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	log.Printf("WhatsApp webhook verification request: mode=%s, token=%s, challenge=%s, expectedToken=%s", mode, token, challenge, h.verifyToken)

	// Validate verify token
	if mode == "subscribe" {
		// If no verify token configured, accept any token (for easier setup)
		if h.verifyToken == "" || token == h.verifyToken {
			log.Printf("WhatsApp webhook verified successfully")
			return c.SendString(challenge)
		}
	}

	log.Printf("WhatsApp webhook verification failed: mode=%s, token=%s, expected=%s", mode, token, h.verifyToken)
	return c.Status(fiber.StatusForbidden).SendString("Verification failed")
}

func (h *WebhookHandler) handleMessage(c *fiber.Ctx) error {
	accountID := c.Params("accountId")
	log.Printf("WhatsApp webhook received for account: %s", accountID)

	// Get WhatsApp account by ID from URL
	account, err := h.repo.GetByIDWithSecret(accountID)
	if err != nil {
		log.Printf("WhatsApp account not found for ID: %s, error: %v", accountID, err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Account not found",
		})
	}

	var payload WebhookPayload
	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		log.Printf("Error parsing WhatsApp webhook: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid payload",
		})
	}

	log.Printf("Received WhatsApp webhook payload: %s", string(c.Body()))

	// Process each entry
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if change.Field != "messages" {
				log.Printf("Skipping non-messages field: %s", change.Field)
				continue
			}

			// Process incoming messages
			for i, msg := range change.Value.Messages {
				// Handle both text and image messages
				if msg.Type != "text" && msg.Type != "image" {
					continue
				}

				// Get contact name
				contactName := msg.From
				if i < len(change.Value.Contacts) {
					contactName = change.Value.Contacts[i].Profile.Name
				}

				// Get or create conversation
				conversationID, err := h.repo.GetOrCreateConversation(
					account.TenantID,
					msg.From,
					contactName,
					msg.From,
					account.ID,
				)
				if err != nil {
					log.Printf("Error getting/creating conversation: %v", err)
					continue
				}

				var content string
				var imageURL string

				if msg.Type == "text" && msg.Text != nil {
					content = msg.Text.Body
				} else if msg.Type == "image" && msg.Image != nil {
					content = "[Image]"
					if msg.Image.Caption != "" {
						content = msg.Image.Caption
					}

					// Download image from WhatsApp and upload to R2
					if h.r2 != nil {
						downloadedURL, err := h.downloadWhatsAppMedia(account.AccessToken, msg.Image.ID)
						if err != nil {
							log.Printf("Failed to download WhatsApp image: %v", err)
						} else {
							uploadedURL, err := h.r2.UploadFromURL(context.Background(), downloadedURL, "whatsapp-images")
							if err != nil {
								log.Printf("Failed to upload WhatsApp image to R2: %v", err)
							} else {
								imageURL = uploadedURL
								log.Printf("WhatsApp image uploaded to R2: %s", imageURL)
							}
						}
					}
				}

				// Save message
				message := &Message{
					ID:             uuid.New().String(),
					ConversationID: conversationID,
					Content:        content,
					ImageURL:       imageURL,
					Sender:         "customer",
					Status:         "received",
					CreatedAt:      parseTimestamp(msg.Timestamp),
				}

				if err := h.repo.CreateMessage(message); err != nil {
					log.Printf("Error saving message: %v", err)
					continue
				}

				// Update conversation last message
				h.repo.UpdateConversationLastMessage(conversationID, content)

				// Broadcast to WebSocket. Built as an explicit map (rather than
				// marshaling `message` directly) because Message's CreatedAt
				// field is tagged json:"createdAt", but the frontend's realtime
				// handler reads payload.message.timestamp.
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
						"customerId":   msg.From,
					},
				})

				log.Printf("Processed WhatsApp message from %s: %s", msg.From, content)

				// Greeting flow reply first — if matched, skip greeting + bot auto-reply
				flowHandled := false
				if h.greetingFlow != nil && content != "" && content != "[Image]" {
					flowHandled = h.greetingFlow(account.ID, msg.From, conversationID, content)
				}

				// Greeting message for new conversations / past cooldown (checked internally)
				if !flowHandled && h.greetingSend != nil {
					go func() {
						if err := h.greetingSend(account.ID, msg.From, conversationID); err != nil {
							log.Printf("[Greeting] Failed to send WhatsApp greeting for conversation %s: %v", conversationID, err)
						}
					}()
				}

				// Bot auto-reply (keyword / AI)
				if !flowHandled && h.botAutoReply != nil && content != "" && content != "[Image]" {
					go h.botAutoReply(conversationID, account.TenantID, content)
				}

				// Auto-enroll into follow-up flow (if any active flow exists for this account)
				if h.followUpAutoEnroll != nil {
					go h.followUpAutoEnroll(conversationID, "whatsapp", account.ID)
				}
			}
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

func parseTimestamp(ts string) time.Time {
	// WhatsApp sends Unix timestamp as string
	var t time.Time
	var unix int64
	if _, err := fmt.Sscanf(ts, "%d", &unix); err == nil {
		t = time.Unix(unix, 0)
	} else {
		t = time.Now()
	}
	return t
}

// downloadWhatsAppMedia downloads media from WhatsApp API and returns the download URL
func (h *WebhookHandler) downloadWhatsAppMedia(accessToken, mediaID string) (string, error) {
	client := NewClient(accessToken, "")
	return client.GetMediaURL(mediaID)
}
