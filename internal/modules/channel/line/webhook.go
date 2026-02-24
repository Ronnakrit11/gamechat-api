package line

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/queue"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// BotAutoReplyFunc is a callback for bot auto-reply logic, injected from outside to avoid circular imports
type BotAutoReplyFunc func(conversationID, tenantID, customerMessage string)

// AppointmentActionFunc handles appointment confirm/reject from LINE message text
type AppointmentActionFunc func(tenantID, appointmentID, action string) error

type WebhookHandler struct {
	service           *Service
	hub               *realtime.Hub
	messageQueue      *queue.MessageQueue
	r2                *storage.R2Storage
	botAutoReply      BotAutoReplyFunc
	appointmentAction AppointmentActionFunc
}

func NewWebhookHandler(service *Service, hub *realtime.Hub, messageQueue *queue.MessageQueue, r2 *storage.R2Storage) *WebhookHandler {
	return &WebhookHandler{
		service:      service,
		hub:          hub,
		messageQueue: messageQueue,
		r2:           r2,
	}
}

func (h *WebhookHandler) SetBotAutoReply(fn BotAutoReplyFunc) {
	h.botAutoReply = fn
}

func (h *WebhookHandler) SetAppointmentAction(fn AppointmentActionFunc) {
	h.appointmentAction = fn
}

type WebhookEvent struct {
	Type       string          `json:"type"`
	Timestamp  int64           `json:"timestamp"`
	Source     WebhookSource   `json:"source"`
	ReplyToken string          `json:"replyToken"`
	Message    *WebhookMessage `json:"message,omitempty"`
}

type WebhookSource struct {
	Type    string `json:"type"`
	UserID  string `json:"userId"`
	GroupID string `json:"groupId,omitempty"`
	RoomID  string `json:"roomId,omitempty"`
}

type WebhookMessage struct {
	ID              string `json:"id"`
	Type            string `json:"type"`
	Text            string `json:"text,omitempty"`
	PackageID       string `json:"packageId,omitempty"`
	StickerID       string `json:"stickerId,omitempty"`
	ContentProvider *struct {
		Type               string `json:"type"`
		OriginalContentURL string `json:"originalContentUrl,omitempty"`
		PreviewImageURL    string `json:"previewImageUrl,omitempty"`
	} `json:"contentProvider,omitempty"`
}

type WebhookBody struct {
	Destination string         `json:"destination"`
	Events      []WebhookEvent `json:"events"`
}

func (h *WebhookHandler) Handle(c *fiber.Ctx) error {
	accountID := c.Params("accountId")

	// Get LINE account
	account, err := h.service.GetByIDWithSecret(accountID)
	if err != nil {
		log.Printf("LINE account not found: %s", accountID)
		return c.SendStatus(fiber.StatusNotFound)
	}

	// Verify signature
	signature := c.Get("X-Line-Signature")
	if !h.verifySignature(c.Body(), signature, account.ChannelSecret) {
		log.Printf("Invalid signature for account: %s", accountID)
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	// Parse webhook body
	var body WebhookBody
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		log.Printf("Failed to parse webhook body: %v", err)
		return c.SendStatus(fiber.StatusBadRequest)
	}

	// Process events
	for _, event := range body.Events {
		if err := h.processEvent(account, &event); err != nil {
			log.Printf("Failed to process event: %v", err)
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

func (h *WebhookHandler) verifySignature(body []byte, signature, channelSecret string) bool {
	mac := hmac.New(sha256.New, []byte(channelSecret))
	mac.Write(body)
	expectedSignature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

func (h *WebhookHandler) processEvent(account *LineAccount, event *WebhookEvent) error {
	switch event.Type {
	case "message":
		// Check if this is an appointment confirm/reject action
		if event.Message != nil && event.Message.Type == "text" && h.appointmentAction != nil {
			text := event.Message.Text
			if handled := h.handleAppointmentAction(account, event, text); handled {
				return nil
			}
		}
		return h.handleMessageEvent(account, event)
	case "follow":
		log.Printf("User followed: %s", event.Source.UserID)
	case "unfollow":
		log.Printf("User unfollowed: %s", event.Source.UserID)
	}
	return nil
}

func (h *WebhookHandler) handleAppointmentAction(account *LineAccount, event *WebhookEvent, text string) bool {
	var appointmentID, action string

	if len(text) > 16 && text[:16] == "ยืนยันนัดหมาย:" {
		appointmentID = text[16:]
		action = "confirmed"
	} else if len(text) > 17 && text[:17] == "ปฏิเสธนัดหมาย:" {
		appointmentID = text[17:]
		action = "cancelled"
	} else {
		return false
	}

	if appointmentID == "" {
		return false
	}

	if err := h.appointmentAction(account.TenantID, appointmentID, action); err != nil {
		log.Printf("[Appointment] Failed to handle action %s for %s: %v", action, appointmentID, err)
	}

	// Send confirmation reply to patient
	client := NewClient(account.AccessToken)
	var replyText string
	if action == "confirmed" {
		replyText = "✅ ยืนยันนัดหมายเรียบร้อยแล้ว ขอบคุณค่ะ"
	} else {
		replyText = "❌ รับทราบค่ะ ได้ยกเลิกนัดหมายให้แล้ว"
	}
	if err := client.ReplyMessage(event.ReplyToken, replyText); err != nil {
		client.PushMessage(event.Source.UserID, replyText)
	}

	log.Printf("[Appointment] Patient %s -> %s appointment %s", event.Source.UserID, action, appointmentID)
	return true
}

func (h *WebhookHandler) handleMessageEvent(account *LineAccount, event *WebhookEvent) error {
	if event.Message == nil {
		return nil
	}

	// Handle text, image, and sticker messages
	if event.Message.Type != "text" && event.Message.Type != "image" && event.Message.Type != "sticker" {
		return nil
	}

	// Handle image messages - download from LINE and upload to R2
	var imageURL string
	var stickerURL string
	content := event.Message.Text

	if event.Message.Type == "image" {
		content = "[Image]" // Default content for image messages
		if h.r2 != nil {
			// Download image from LINE API
			lineImageURL := fmt.Sprintf("https://api-data.line.me/v2/bot/message/%s/content", event.Message.ID)
			authHeader := "Bearer " + account.AccessToken

			uploadedURL, err := h.r2.UploadFromURLWithAuth(context.Background(), lineImageURL, authHeader, "line-images")
			if err != nil {
				log.Printf("Failed to upload LINE image to R2: %v", err)
			} else {
				imageURL = uploadedURL
				log.Printf("LINE image uploaded to R2: %s", imageURL)
			}
		} else {
			log.Printf("R2 storage not configured, image will not be saved")
		}
	} else if event.Message.Type == "sticker" {
		content = "[Sticker]"
		// LINE sticker URL format
		if event.Message.PackageID != "" && event.Message.StickerID != "" {
			stickerURL = fmt.Sprintf("https://stickershop.line-scdn.net/stickershop/v1/sticker/%s/iPhone/sticker.png", event.Message.StickerID)
			log.Printf("LINE sticker received: packageId=%s, stickerId=%s, url=%s", event.Message.PackageID, event.Message.StickerID, stickerURL)
		}
	}

	// Determine if this is a group chat
	isGroup := event.Source.Type == "group" || event.Source.Type == "room"
	groupID := event.Source.GroupID
	if groupID == "" {
		groupID = event.Source.RoomID
	}

	log.Printf("LINE webhook: source.type=%s, userId=%s, groupId=%s, isGroup=%v",
		event.Source.Type, event.Source.UserID, groupID, isGroup)

	// Get sender profile for group chats
	var senderName, senderAvatar string
	if isGroup && event.Source.UserID != "" {
		client := NewClient(account.AccessToken)
		if groupID != "" {
			// Try to get group member profile first
			profile, err := client.GetGroupMemberProfile(groupID, event.Source.UserID)
			if err == nil {
				senderName = profile.DisplayName
				senderAvatar = profile.PictureURL
				log.Printf("LINE: Got group member profile for %s: name=%s", event.Source.UserID, senderName)
			} else {
				log.Printf("LINE: Failed to get group member profile: %v", err)
			}
		}
		// Fallback to regular profile if group member profile failed
		if senderName == "" {
			profile, err := client.GetProfile(event.Source.UserID)
			if err == nil {
				senderName = profile.DisplayName
				senderAvatar = profile.PictureURL
			}
		}
	}

	// If queue is available, push to queue for async processing
	if h.messageQueue != nil {
		msg := &queue.IncomingMessage{
			LineAccountID: account.ID,
			LineUserID:    event.Source.UserID,
			MessageID:     event.Message.ID,
			MessageType:   event.Message.Type,
			Content:       content,
			ImageURL:      imageURL,
			StickerURL:    stickerURL,
			ReplyToken:    event.ReplyToken,
			Timestamp:     time.Now(),
			Platform:      "line",
			IsGroup:       isGroup,
			GroupID:       groupID,
			SenderName:    senderName,
			SenderAvatar:  senderAvatar,
		}
		if err := h.messageQueue.PushIncoming(context.Background(), msg); err != nil {
			log.Printf("Failed to push message to queue, processing synchronously: %v", err)
			// Fall through to synchronous processing
		} else {
			log.Printf("Message queued for processing: %s", event.Message.ID)
			return nil
		}
	}

	// Synchronous processing (fallback or when queue is not available)
	return h.processMessageSync(account, event)
}

func (h *WebhookHandler) processMessageSync(account *LineAccount, event *WebhookEvent) error {
	// Determine if this is a group chat
	isGroup := event.Source.Type == "group" || event.Source.Type == "room"
	groupID := event.Source.GroupID
	if groupID == "" {
		groupID = event.Source.RoomID
	}

	// Create or get conversation
	conversation, err := h.service.GetOrCreateConversationWithGroup(account, event.Source.UserID, groupID, isGroup)
	if err != nil {
		return err
	}

	// Save message
	message, err := h.service.SaveIncomingMessage(conversation.ID, event.Message.Text, event.ReplyToken)
	if err != nil {
		return err
	}

	// Broadcast new message to WebSocket clients
	h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "new_message",
		Payload: map[string]interface{}{
			"conversationId": conversation.ID,
			"message":        message,
		},
	})

	// Also broadcast conversation update for inbox list
	h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "conversation_update",
		Payload: map[string]interface{}{
			"id":              conversation.ID,
			"customerId":      conversation.CustomerID,
			"customerName":    conversation.CustomerName,
			"customerAvatar":  conversation.CustomerAvatar,
			"lineAccountId":   conversation.LineAccountID,
			"lineAccountName": account.Name,
			"platform":        "line",
			"lastMessage":     event.Message.Text,
			"lastMessageAt":   message.CreatedAt,
			"unreadCount":     conversation.UnreadCount + 1,
			"status":          conversation.Status,
		},
	})

	// Bot auto-reply (if configured)
	if h.botAutoReply != nil && event.Message.Text != "" {
		go h.botAutoReply(conversation.ID, account.TenantID, event.Message.Text)
	}

	return nil
}
