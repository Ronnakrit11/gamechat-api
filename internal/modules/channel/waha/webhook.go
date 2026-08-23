package waha

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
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
// accountID is the internal waha_accounts.id. Returns true if the flow handled the message.
type GreetingFlowFunc func(accountID, customerID, conversationID, messageText string) bool

// GreetingSendFunc sends the greeting message for new conversations (cooldown checked internally).
type GreetingSendFunc func(accountID, customerID, conversationID string) error

// FollowUpAutoEnrollFunc enrolls a conversation into the default follow-up flow for the channel account.
type FollowUpAutoEnrollFunc func(conversationID, channelType, accountID string)

type WebhookHandler struct {
	repo               *Repository
	hub                *realtime.Hub
	client             *Client
	r2                 *storage.R2Storage
	botAutoReply       BotAutoReplyFunc
	greetingFlow       GreetingFlowFunc
	greetingSend       GreetingSendFunc
	followUpAutoEnroll FollowUpAutoEnrollFunc
}

func NewWebhookHandler(repo *Repository, hub *realtime.Hub, client *Client, r2 *storage.R2Storage) *WebhookHandler {
	return &WebhookHandler{
		repo:   repo,
		hub:    hub,
		client: client,
		r2:     r2,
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

// WAHA webhook event types
type WebhookEvent struct {
	Event   string          `json:"event"`
	Session string          `json:"session"`
	Payload json.RawMessage `json:"payload"`
}

type MediaInfo struct {
	URL      string `json:"url"`
	Mimetype string `json:"mimetype,omitempty"`
	Filename string `json:"filename,omitempty"`
	Error    string `json:"error,omitempty"`
}

type MessagePayload struct {
	ID         string     `json:"id"`
	Timestamp  int64      `json:"timestamp"`
	From       string     `json:"from"`
	To         string     `json:"to"`
	Body       string     `json:"body"`
	FromMe     bool       `json:"fromMe"`
	HasMedia   bool       `json:"hasMedia"`
	Media      *MediaInfo `json:"media,omitempty"`
	Type       string     `json:"type"`
	NotifyName string     `json:"notifyName,omitempty"`
}

type SessionStatusPayload struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type MePayload struct {
	ID          string `json:"id"`
	PushName    string `json:"pushName"`
	PhoneNumber string `json:"phoneNumber,omitempty"`
}

func (h *WebhookHandler) Handle(c *fiber.Ctx) error {
	sessionName := c.Params("sessionName")

	log.Printf("WAHA webhook received for session: %s", sessionName)
	log.Printf("WAHA webhook body: %s", string(c.Body()))

	var event WebhookEvent
	if err := json.Unmarshal(c.Body(), &event); err != nil {
		log.Printf("WAHA webhook: failed to parse body: %v", err)
		return c.SendStatus(fiber.StatusOK)
	}

	// Get account by session name
	account, err := h.repo.GetBySessionName(sessionName)
	if err != nil {
		log.Printf("WAHA webhook: account not found for session %s: %v", sessionName, err)
		return c.SendStatus(fiber.StatusOK)
	}

	switch event.Event {
	case "session.status":
		h.handleSessionStatus(account, event.Payload)
	case "message":
		// Only handle "message" event, ignore "message.any" to avoid duplicates
		h.handleMessage(account, event.Payload)
	case "message.any":
		// Skip - already handled by "message" event
		log.Printf("WAHA webhook: skipping message.any to avoid duplicate")
	case "message.ack":
		// Message acknowledgment - can be used for read receipts
		log.Printf("WAHA webhook: message ack received")
	default:
		log.Printf("WAHA webhook: unknown event type: %s", event.Event)
	}

	return c.SendStatus(fiber.StatusOK)
}

func (h *WebhookHandler) handleSessionStatus(account *WAHAAccount, payload json.RawMessage) {
	var status SessionStatusPayload
	if err := json.Unmarshal(payload, &status); err != nil {
		log.Printf("WAHA webhook: failed to parse session status: %v", err)
		return
	}

	log.Printf("WAHA webhook: session %s status changed to %s", account.SessionName, status.Status)

	// Update account status
	h.repo.UpdateStatus(account.ID, status.Status)

	// Broadcast status update
	h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "waha_status_changed",
		Payload: map[string]interface{}{
			"accountId": account.ID,
			"status":    status.Status,
		},
	})
}

func (h *WebhookHandler) handleMessage(account *WAHAAccount, payload json.RawMessage) {
	var msg MessagePayload
	if err := json.Unmarshal(payload, &msg); err != nil {
		log.Printf("WAHA webhook: failed to parse message: %v", err)
		return
	}

	// Skip messages sent by us
	if msg.FromMe {
		return
	}

	// Skip WhatsApp Channels/newsletters and the status-updates broadcast
	// feed — these are not real customer conversations. Note: "@lid" is
	// NOT a reliable spam signal — WhatsApp's Linked ID rollout means
	// regular 1:1 contacts can also appear as "...@lid" instead of
	// "...@c.us", so it must not be filtered here.
	if strings.HasSuffix(msg.From, "@newsletter") || msg.From == "status@broadcast" {
		log.Printf("WAHA webhook: skipping non-customer message from %s", msg.From)
		return
	}

	// Skip non-text messages for now (can be extended later)
	if msg.Body == "" && !msg.HasMedia {
		return
	}

	// Extract customer ID (phone number)
	customerID := msg.From
	customerName := msg.NotifyName
	if customerName == "" {
		customerName = customerID
	}

	// Try to get better name from contact API
	if h.client != nil {
		contactInfo, err := h.client.GetContactInfo(account.SessionName, customerID)
		if err == nil && contactInfo != nil {
			// Prefer name > pushname > notifyName
			if contactInfo.Name != "" {
				customerName = contactInfo.Name
			} else if contactInfo.PushName != "" {
				customerName = contactInfo.PushName
			}
		}
	}

	// Get or create conversation
	conv, err := h.repo.GetOrCreateConversation(account.ID, customerID, customerName, account.TenantID)
	if err != nil {
		log.Printf("WAHA webhook: failed to get/create conversation: %v", err)
		return
	}

	// Fetch profile picture if not already set
	if conv.CustomerAvatar == "" && h.client != nil {
		profilePicURL, err := h.client.GetProfilePicture(account.SessionName, customerID)
		if err == nil && profilePicURL != "" {
			h.repo.UpdateConversationAvatar(conv.ID, profilePicURL)
			conv.CustomerAvatar = profilePicURL
			log.Printf("WAHA webhook: updated profile picture for %s", customerName)
		}
	}

	// Prepare message content
	messageText := msg.Body
	var imageURL string
	if msg.HasMedia && msg.Media != nil && msg.Media.URL != "" {
		// WAHA's media.url only resolves inside the backend's own network
		// (it's WAHA's internal base URL), so it's not viewable directly
		// from the admin's browser. Re-host it on R2 like the other
		// channels do, so the stored URL is publicly viewable.
		if h.r2 != nil {
			uploadedURL, err := h.downloadAndUploadMedia(msg.Media.URL)
			if err != nil {
				log.Printf("WAHA webhook: failed to re-host media: %v", err)
			} else {
				imageURL = uploadedURL
			}
		}
		if imageURL == "" {
			imageURL = msg.Media.URL
		}
		if messageText == "" {
			messageText = "[Media]"
		}
	}

	// Save message to database
	msgID := uuid.New().String()
	now := time.Now()

	insertQuery := `
		INSERT INTO messages (id, conversation_id, content, image_url, sender, status, created_at)
		VALUES ($1, $2, $3, $4, 'customer', 'received', $5)
	`
	_, err = h.repo.db.DB.Exec(insertQuery, msgID, conv.ID, messageText, imageURL, now)
	if err != nil {
		log.Printf("WAHA webhook: failed to save message: %v", err)
		return
	}

	// Update conversation last message
	h.repo.UpdateConversationLastMessage(conv.ID, messageText)

	// Broadcast new message
	h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "new_message",
		Payload: map[string]interface{}{
			"conversationId": conv.ID,
			"message": map[string]interface{}{
				"id":        msgID,
				"content":   messageText,
				"imageUrl":  imageURL,
				"sender":    "customer",
				"status":    "received",
				"timestamp": now,
			},
		},
	})

	// Broadcast conversation update
	h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "conversation_update",
		Payload: map[string]interface{}{
			"id":            conv.ID,
			"lastMessage":   messageText,
			"lastMessageAt": now,
			"customerName":  customerName,
		},
	})

	log.Printf("WAHA webhook: received message from %s: %s", customerName, messageText)

	// Greeting flow reply first — if matched, skip greeting + bot auto-reply
	flowHandled := false
	if h.greetingFlow != nil && messageText != "" && messageText != "[Media]" {
		flowHandled = h.greetingFlow(account.ID, customerID, conv.ID, messageText)
	}

	// Greeting message for new conversations / past cooldown (checked internally)
	if !flowHandled && h.greetingSend != nil {
		go func() {
			if err := h.greetingSend(account.ID, customerID, conv.ID); err != nil {
				log.Printf("[Greeting] Failed to send WAHA greeting for conversation %s: %v", conv.ID, err)
			}
		}()
	}

	// Bot auto-reply (keyword / AI)
	if !flowHandled && h.botAutoReply != nil && messageText != "" && messageText != "[Media]" {
		go h.botAutoReply(conv.ID, account.TenantID, messageText)
	}

	// Auto-enroll into follow-up flow (if any active flow exists for this account) —
	// channelType is "whatsapp" since WAHA shares the WhatsApp product channel.
	if h.followUpAutoEnroll != nil {
		go h.followUpAutoEnroll(conv.ID, "whatsapp", account.ID)
	}
}

// downloadAndUploadMedia fetches a media file from WAHA's internal file
// server (authenticating with the WAHA API key if one is configured) and
// re-uploads it to R2, returning a publicly viewable URL.
func (h *WebhookHandler) downloadAndUploadMedia(mediaURL string) (string, error) {
	req, err := http.NewRequest("GET", mediaURL, nil)
	if err != nil {
		return "", err
	}
	if h.client != nil && h.client.APIKey != "" {
		req.Header.Set("X-Api-Key", h.client.APIKey)
	}

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("WAHA media download failed: status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "image/jpeg"
	}

	return h.r2.UploadFile(context.Background(), data, contentType, "waha-media")
}
