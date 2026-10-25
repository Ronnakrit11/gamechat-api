package facebook

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type BotAutoReplyFunc func(conversationID, tenantID, customerMessage string)

// GreetingFlowFunc checks if the incoming message matches a greeting flow trigger.
// pageID is the internal facebook_pages.id (UUID). Returns true if the flow handled the message.
type GreetingFlowFunc func(pageID, senderID, conversationID, messageText string) bool

// GreetingSendFunc sends the greeting message for new conversations (cooldown checked internally).
type GreetingSendFunc func(pageID, senderID, conversationID string) error

type WebhookHandler struct {
	repo         *Repository
	hub          *realtime.Hub
	r2           *storage.R2Storage
	botAutoReply BotAutoReplyFunc
	greetingFlow GreetingFlowFunc
	greetingSend GreetingSendFunc
	slipHook     SlipHookFunc

	// instagramFallback receives Instagram events that Meta delivers to the Facebook callback URL
	// (Instagram messaging via Facebook Login is subscribed through the Page).
	instagramFallback fiber.Handler
}

// SlipHookFunc verifies an image as a payment slip; true when it answered the customer.
type SlipHookFunc func(pageID, senderID, conversationID, imageURL string) bool

func (h *WebhookHandler) SetInstagramFallback(fn fiber.Handler) { h.instagramFallback = fn }

func (h *WebhookHandler) SetSlipHook(fn SlipHookFunc) { h.slipHook = fn }

func NewWebhookHandler(repo *Repository, hub *realtime.Hub, r2 *storage.R2Storage) *WebhookHandler {
	return &WebhookHandler{
		repo: repo,
		hub:  hub,
		r2:   r2,
	}
}

func (h *WebhookHandler) SetBotAutoReply(fn BotAutoReplyFunc) {
	h.botAutoReply = fn
}

func (h *WebhookHandler) SetGreetingHooks(flowFn GreetingFlowFunc, sendFn GreetingSendFunc) {
	h.greetingFlow = flowFn
	h.greetingSend = sendFn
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
			} `json:"message"`
			Postback *struct {
				Title   string `json:"title"`
				Payload string `json:"payload"`
			} `json:"postback"`
		} `json:"messaging"`
	} `json:"entry"`
}

func (h *WebhookHandler) Handle(c *fiber.Ctx) error {
	if c.Method() == "GET" {
		return h.Verify(c)
	}

	// Log raw webhook body for debugging
	log.Printf("Facebook webhook raw body: %s", string(c.Body()))

	var event WebhookEvent
	if err := json.Unmarshal(c.Body(), &event); err != nil {
		log.Printf("Facebook webhook: failed to parse body: %v", err)
		return c.SendStatus(fiber.StatusOK)
	}

	if event.Object == "instagram" && h.instagramFallback != nil {
		log.Printf("Facebook webhook: forwarding Instagram event to the Instagram handler")
		return h.instagramFallback(c)
	}
	if event.Object != "page" {
		log.Printf("Facebook webhook: unexpected object type: %s", event.Object)
		return c.SendStatus(fiber.StatusOK)
	}

	for _, entry := range event.Entry {
		pageID := entry.ID

		page, err := h.repo.GetByPageID(pageID)
		if err != nil {
			log.Printf("Facebook webhook: page not found for ID %s: %v", pageID, err)
			// The entry may be an Instagram professional account ID rather than a Page ID.
			if h.instagramFallback != nil {
				return h.instagramFallback(c)
			}
			continue
		}

		for _, messaging := range entry.Messaging {
			if messaging.Sender.ID == pageID {
				continue
			}

			senderID := messaging.Sender.ID

			client := NewClient(page.PageAccessToken, page.PageID)
			profile, err := client.GetUserProfile(senderID)
			customerName := senderID
			customerAvatar := ""
			if err != nil {
				log.Printf("Facebook webhook: failed to get user profile for %s: %v", senderID, err)
			} else {
				if profile.Name != "" {
					customerName = profile.Name
				}
				if profile.ProfilePic != "" {
					customerAvatar = profile.ProfilePic
				}
				log.Printf("Facebook webhook: got user profile - Name: %s, Avatar: %s", profile.Name, profile.ProfilePic)
			}

			conv, err := h.repo.GetOrCreateConversationWithAvatar(page.ID, senderID, customerName, customerAvatar, page.TenantID)
			if err != nil {
				log.Printf("Facebook webhook: failed to get/create conversation: %v", err)
				continue
			}

			if messaging.Message != nil {
				messageText := messaging.Message.Text
				var imageURL string
				var stickerURL string

				if len(messaging.Message.Attachments) > 0 {
					for _, att := range messaging.Message.Attachments {
						if att.Type == "image" && att.Payload.URL != "" {
							imageURL = att.Payload.URL
							if messageText == "" {
								messageText = "[Image]"
							}
							break
						} else if att.Type == "sticker" && att.Payload.URL != "" {
							stickerURL = att.Payload.URL
							if messageText == "" {
								messageText = "[Sticker]"
							}
							log.Printf("Facebook sticker received: url=%s", stickerURL)
							break
						}
					}
				}

				if messageText == "" && imageURL == "" && stickerURL == "" {
					continue
				}

				// Use Facebook message ID (mid) for deduplication
				externalID := messaging.Message.Mid
				msgID := uuid.New().String()
				now := time.Now()

				// Use ON CONFLICT to handle duplicate messages from Facebook
				insertQuery := `
					INSERT INTO messages (id, conversation_id, content, image_url, sticker_url, sender, status, external_id, created_at)
					VALUES ($1, $2, $3, $4, $5, 'customer', 'received', $6, $7)
					ON CONFLICT (external_id) WHERE external_id IS NOT NULL DO NOTHING
				`
				result, err := h.repo.db.DB.Exec(insertQuery, msgID, conv.ID, messageText, imageURL, stickerURL, externalID, now)
				if err != nil {
					log.Printf("Facebook webhook: failed to save message: %v", err)
					continue
				}

				// Check if message was actually inserted (skip if duplicate)
				rowsAffected, _ := result.RowsAffected()
				if rowsAffected == 0 && externalID != "" {
					log.Printf("Facebook webhook: duplicate message skipped: %s", externalID)
					continue
				}

				h.repo.UpdateConversationLastMessage(conv.ID, messageText)

				h.hub.BroadcastToTenant(page.TenantID, realtime.Message{
					Type: "new_message",
					Payload: map[string]interface{}{
						"conversationId": conv.ID,
						"message": map[string]interface{}{
							"id":         msgID,
							"content":    messageText,
							"imageUrl":   imageURL,
							"stickerUrl": stickerURL,
							"sender":     "customer",
							"status":     "received",
							"timestamp":  now,
						},
					},
				})

				h.hub.BroadcastToTenant(page.TenantID, realtime.Message{
					Type: "conversation_update",
					Payload: map[string]interface{}{
						"id":             conv.ID,
						"lastMessage":    messageText,
						"lastMessageAt":  now,
						"customerName":   customerName,
						"customerId":     senderID,
						"platform":       "facebook",
						"facebookPageId": page.ID,
					},
				})

				log.Printf("Facebook webhook: received message from %s: %s", customerName, messageText)

				// Greeting flow reply first — if matched, skip greeting + bot auto-reply
				flowHandled := false
				if h.greetingFlow != nil && messageText != "" && messageText != "[Image]" && messageText != "[Sticker]" {
					flowHandled = h.greetingFlow(page.ID, senderID, conv.ID, messageText)
				}
				if h.slipHook != nil && imageURL != "" {
					flowHandled = h.slipHook(page.ID, senderID, conv.ID, imageURL)
				}

				// Greeting message for new conversations / past cooldown (checked internally)
				if !flowHandled && h.greetingSend != nil {
					go func() {
						if err := h.greetingSend(page.ID, senderID, conv.ID); err != nil {
							log.Printf("[Greeting] Failed to send Facebook greeting for conversation %s: %v", conv.ID, err)
						}
					}()
				}

				// Bot auto-reply
				if !flowHandled && h.botAutoReply != nil && messageText != "" && messageText != "[Image]" && messageText != "[Sticker]" {
					go h.botAutoReply(conv.ID, page.TenantID, messageText)
				}
			}

			if messaging.Postback != nil {
				log.Printf("Facebook webhook: received postback from %s: title=%s payload=%s", customerName, messaging.Postback.Title, messaging.Postback.Payload)

				postbackText := messaging.Postback.Title
				if postbackText == "" {
					postbackText = messaging.Postback.Payload
				}

				if postbackText == "" {
					continue
				}

				// Save postback as a customer message (same as regular messages)
				msgID := uuid.New().String()
				now := time.Now()
				insertQuery := `
					INSERT INTO messages (id, conversation_id, content, sender, status, created_at)
					VALUES ($1, $2, $3, 'customer', 'received', $4)
				`
				_, err := h.repo.db.DB.Exec(insertQuery, msgID, conv.ID, postbackText, now)
				if err != nil {
					log.Printf("Facebook webhook: failed to save postback message: %v", err)
				} else {
					h.repo.UpdateConversationLastMessage(conv.ID, postbackText)

					h.hub.BroadcastToTenant(page.TenantID, realtime.Message{
						Type: "new_message",
						Payload: map[string]interface{}{
							"conversationId": conv.ID,
							"message": map[string]interface{}{
								"id":        msgID,
								"content":   postbackText,
								"sender":    "customer",
								"status":    "received",
								"timestamp": now,
							},
						},
					})

					h.hub.BroadcastToTenant(page.TenantID, realtime.Message{
						Type: "conversation_update",
						Payload: map[string]interface{}{
							"id":             conv.ID,
							"lastMessage":    postbackText,
							"lastMessageAt":  now,
							"customerName":   customerName,
							"customerId":     senderID,
							"platform":       "facebook",
							"facebookPageId": page.ID,
						},
					})
				}

				// Run greeting flow with postback title as trigger text
				flowHandled := false
				if h.greetingFlow != nil {
					flowHandled = h.greetingFlow(page.ID, senderID, conv.ID, postbackText)
				}

				// Greeting message for new conversations
				if !flowHandled && h.greetingSend != nil {
					go func() {
						if err := h.greetingSend(page.ID, senderID, conv.ID); err != nil {
							log.Printf("[Greeting] Failed to send Facebook greeting for conversation %s: %v", conv.ID, err)
						}
					}()
				}

				// Bot auto-reply
				if !flowHandled && h.botAutoReply != nil {
					go h.botAutoReply(conv.ID, page.TenantID, postbackText)
				}
			}
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

func (h *WebhookHandler) Verify(c *fiber.Ctx) error {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	verifyToken := "nooknew"

	if mode == "subscribe" && token == verifyToken {
		log.Printf("Facebook webhook verified successfully")
		return c.SendString(challenge)
	}

	log.Printf("Facebook webhook verification failed: mode=%s, token=%s", mode, token)
	return c.Status(fiber.StatusForbidden).SendString("Verification failed")
}
