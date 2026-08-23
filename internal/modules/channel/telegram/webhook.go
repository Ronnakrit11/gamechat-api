package telegram

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/gotd/td/tg"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// BotAutoReplyFunc is invoked after saving an incoming customer message, to run
// keyword/AI auto-reply if enabled for the conversation.
type BotAutoReplyFunc func(conversationID, tenantID, customerMessage string)

// GreetingFlowFunc checks if the incoming message matches a greeting flow trigger.
// accountID is the internal telegram_accounts.id. Returns true if the flow handled the message.
type GreetingFlowFunc func(accountID, customerID, conversationID, messageText string) bool

// GreetingSendFunc sends the greeting message for new conversations (cooldown checked internally).
type GreetingSendFunc func(accountID, customerID, conversationID string) error

// FollowUpAutoEnrollFunc enrolls a conversation into the default follow-up flow for the channel account.
type FollowUpAutoEnrollFunc func(conversationID, channelType, accountID string)

type WebhookHandler struct {
	repo               *Repository
	hub                *realtime.Hub
	r2                 *storage.R2Storage
	manager            *TelegramManager
	botAutoReply       BotAutoReplyFunc
	greetingFlow       GreetingFlowFunc
	greetingSend       GreetingSendFunc
	followUpAutoEnroll FollowUpAutoEnrollFunc
}

func NewWebhookHandler(repo *Repository, hub *realtime.Hub, r2 *storage.R2Storage) *WebhookHandler {
	return &WebhookHandler{
		repo: repo,
		hub:  hub,
		r2:   r2,
	}
}

func (h *WebhookHandler) SetManager(manager *TelegramManager) {
	h.manager = manager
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

// runPostSaveHooks runs greeting flow / greeting send / bot auto-reply / follow-up
// enrollment after an incoming Telegram message has been saved. customerID is the
// Telegram user ID (string form) used as the greeting/flow recipient.
func (h *WebhookHandler) runPostSaveHooks(account *TelegramAccount, customerID, conversationID, messageText string) {
	flowHandled := false
	if h.greetingFlow != nil && messageText != "" {
		flowHandled = h.greetingFlow(account.ID, customerID, conversationID, messageText)
	}

	if !flowHandled && h.greetingSend != nil {
		go func() {
			if err := h.greetingSend(account.ID, customerID, conversationID); err != nil {
				log.Printf("[Greeting] Failed to send Telegram greeting for conversation %s: %v", conversationID, err)
			}
		}()
	}

	if !flowHandled && h.botAutoReply != nil && messageText != "" {
		go h.botAutoReply(conversationID, account.TenantID, messageText)
	}

	if h.followUpAutoEnroll != nil {
		go h.followUpAutoEnroll(conversationID, "telegram", account.ID)
	}
}

type IncomingMessage struct {
	FromUserID   int64  `json:"fromUserId"`
	FromUsername string `json:"fromUsername"`
	FromName     string `json:"fromName"`
	ChatID       int64  `json:"chatId"`
	Text         string `json:"text"`
	ImageURL     string `json:"imageUrl"`
}

func (h *WebhookHandler) Handle(c *fiber.Ctx) error {
	userIDStr := c.Params("userId")
	if userIDStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "User ID is required",
		})
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	account, err := h.repo.GetByUserID(userID)
	if err != nil {
		log.Printf("Telegram webhook: account not found for user %d", userID)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Account not found",
		})
	}

	var msg IncomingMessage
	if err := c.BodyParser(&msg); err != nil {
		log.Printf("Telegram webhook: failed to parse body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	go h.handleMessage(account, &msg)

	return c.SendStatus(fiber.StatusOK)
}

func (h *WebhookHandler) handleMessage(account *TelegramAccount, msg *IncomingMessage) {
	if msg.FromUserID == 0 || msg.ChatID == 0 {
		return
	}

	customerID := fmt.Sprintf("%d", msg.FromUserID)
	customerName := msg.FromName
	if customerName == "" && msg.FromUsername != "" {
		customerName = "@" + msg.FromUsername
	}
	if customerName == "" {
		customerName = customerID
	}

	conv, err := h.repo.GetOrCreateConversation(account.ID, msg.ChatID, customerID, customerName, "", account.TenantID)
	if err != nil {
		log.Printf("Telegram webhook: failed to get/create conversation: %v", err)
		return
	}

	messageText := msg.Text
	imageURL := msg.ImageURL

	if imageURL != "" && h.r2 != nil {
		folder := fmt.Sprintf("telegram/%s", account.TenantID)
		uploadedURL, err := h.r2.UploadFromURL(context.Background(), imageURL, folder)
		if err == nil {
			imageURL = uploadedURL
		}
	}

	if messageText == "" && imageURL == "" {
		return
	}

	dbMsg := &Message{
		ID:             uuid.New().String(),
		ConversationID: conv.ID,
		Content:        messageText,
		ImageURL:       imageURL,
		Sender:         "customer",
		Status:         "received",
		Timestamp:      time.Now(),
	}

	if err := h.repo.CreateMessage(dbMsg); err != nil {
		log.Printf("Telegram webhook: failed to create message: %v", err)
		return
	}

	lastMsg := messageText
	if lastMsg == "" && imageURL != "" {
		lastMsg = "[Image]"
	}
	if err := h.repo.UpdateLastMessage(conv.ID, lastMsg); err != nil {
		log.Printf("Telegram webhook: failed to update last message: %v", err)
	}

	if h.hub != nil {
		h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
			Type: "new_message",
			Payload: map[string]interface{}{
				"conversationId": conv.ID,
				"message": map[string]interface{}{
					"id":        dbMsg.ID,
					"sender":    dbMsg.Sender,
					"content":   dbMsg.Content,
					"imageUrl":  dbMsg.ImageURL,
					"timestamp": dbMsg.Timestamp,
					"status":    dbMsg.Status,
				},
				"conversation": map[string]interface{}{
					"id":                conv.ID,
					"customerId":        conv.CustomerID,
					"customerName":      customerName,
					"telegramAccountId": account.ID,
					"platform":          "telegram",
					"lastMessage":       lastMsg,
					"lastMessageAt":     dbMsg.Timestamp,
				},
			},
		})
	}

	log.Printf("Telegram webhook: processed message from %s in conversation %s", customerName, conv.ID)

	h.runPostSaveHooks(account, customerID, conv.ID, messageText)
}

// HandleIncomingMessage handles messages from MTProto updates
func (h *WebhookHandler) HandleIncomingMessage(ctx context.Context, accountID string, msg *tg.Message, user *tg.User) {
	if msg == nil {
		return
	}

	account, err := h.repo.GetByID(accountID)
	if err != nil {
		log.Printf("Telegram MTProto: account not found: %s", accountID)
		return
	}

	// Get sender info
	var customerID string
	var customerName string
	var customerAvatar string
	var chatID int64

	if user != nil {
		customerID = fmt.Sprintf("%d", user.ID)
		customerName = user.FirstName
		if user.LastName != "" {
			customerName += " " + user.LastName
		}
		if customerName == "" && user.Username != "" {
			customerName = "@" + user.Username
		}
		chatID = user.ID

		// Download and upload user photo to R2 if available
		if user.Photo != nil && h.manager != nil && h.r2 != nil {
			photoData, err := h.manager.DownloadUserPhoto(accountID, user)
			if err == nil && len(photoData) > 0 {
				folder := fmt.Sprintf("telegram/avatars/%s", account.TenantID)
				filename := fmt.Sprintf("%d.jpg", user.ID)
				uploadedURL, err := h.r2.UploadBytes(context.Background(), photoData, folder, filename, "image/jpeg")
				if err == nil {
					customerAvatar = uploadedURL
				} else {
					log.Printf("Telegram: failed to upload avatar: %v", err)
				}
			}
		}
	} else if peerUser, ok := msg.PeerID.(*tg.PeerUser); ok {
		customerID = fmt.Sprintf("%d", peerUser.UserID)
		customerName = customerID
		chatID = peerUser.UserID
	} else {
		return
	}

	if customerName == "" {
		customerName = customerID
	}

	conv, err := h.repo.GetOrCreateConversation(account.ID, chatID, customerID, customerName, customerAvatar, account.TenantID)
	if err != nil {
		log.Printf("Telegram MTProto: failed to get/create conversation: %v", err)
		return
	}

	messageText := msg.Message
	if messageText == "" {
		return
	}

	dbMsg := &Message{
		ID:             uuid.New().String(),
		ConversationID: conv.ID,
		Content:        messageText,
		Sender:         "customer",
		Status:         "received",
		Timestamp:      time.Now(),
	}

	if err := h.repo.CreateMessage(dbMsg); err != nil {
		log.Printf("Telegram MTProto: failed to create message: %v", err)
		return
	}

	if err := h.repo.UpdateLastMessage(conv.ID, messageText); err != nil {
		log.Printf("Telegram MTProto: failed to update last message: %v", err)
	}

	if h.hub != nil {
		h.hub.BroadcastToTenant(account.TenantID, realtime.Message{
			Type: "new_message",
			Payload: map[string]interface{}{
				"conversationId": conv.ID,
				"message": map[string]interface{}{
					"id":        dbMsg.ID,
					"sender":    dbMsg.Sender,
					"content":   dbMsg.Content,
					"timestamp": dbMsg.Timestamp,
					"status":    dbMsg.Status,
				},
				"conversation": map[string]interface{}{
					"id":                conv.ID,
					"customerId":        conv.CustomerID,
					"customerName":      customerName,
					"telegramAccountId": account.ID,
					"platform":          "telegram",
					"lastMessage":       messageText,
					"lastMessageAt":     dbMsg.Timestamp,
				},
			},
		})
	}

	log.Printf("Telegram MTProto: received message from %s: %s", customerName, messageText)

	h.runPostSaveHooks(account, customerID, conv.ID, messageText)
}
