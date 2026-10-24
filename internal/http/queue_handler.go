package http

import (
	"context"
	"log"
	"time"

	"github.com/ronnakrit/chat-api/internal/modules/aisettings"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/followup"
	"github.com/ronnakrit/chat-api/internal/modules/greeting"
	"github.com/ronnakrit/chat-api/internal/modules/inbox"
	"github.com/ronnakrit/chat-api/internal/modules/knowledge"
	"github.com/ronnakrit/chat-api/internal/queue"
	"github.com/ronnakrit/chat-api/internal/realtime"
)

// ProcessIncomingMessage handles incoming messages from the queue
func ProcessIncomingMessage(ctx context.Context, msg *queue.IncomingMessage, lineService *line.Service, hub *realtime.Hub, inboxService *inbox.Service, knowledgeService *knowledge.Service, aiReplyService *aisettings.AIReplyService, aiSettingsService *aisettings.Service, followUpService *followup.Service, greetingService *greeting.Service) error {
	log.Printf("Processing queued message: %s from user %s (platform: %s, isGroup: %v)", msg.MessageID, msg.LineUserID, msg.Platform, msg.IsGroup)

	// Get LINE account
	account, err := lineService.GetByIDWithSecret(msg.LineAccountID)
	if err != nil {
		log.Printf("Failed to get LINE account: %v", err)
		return err
	}

	// Create or get conversation (with group support)
	conversation, err := lineService.GetOrCreateConversationWithGroup(account, msg.LineUserID, msg.GroupID, msg.IsGroup)
	if err != nil {
		log.Printf("Failed to get/create conversation: %v", err)
		return err
	}

	// Save message (with image URL, sticker URL, external ID, and sender info for group chats)
	message, err := lineService.SaveIncomingMessageFull(conversation.ID, msg.Content, msg.ImageURL, msg.StickerURL, msg.ReplyToken, msg.MessageID, msg.SenderName, msg.SenderAvatar)
	if err != nil {
		log.Printf("Failed to save message: %v", err)
		return err
	}

	// If message is nil, it was a duplicate - skip broadcasting
	if message == nil {
		log.Printf("Duplicate message skipped: %s", msg.MessageID)
		return nil
	}

	// Broadcast new message to WebSocket clients
	hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "new_message",
		Payload: map[string]interface{}{
			"conversationId": conversation.ID,
			"message":        message,
		},
	})

	// Also broadcast conversation update for inbox list
	hub.BroadcastToTenant(account.TenantID, realtime.Message{
		Type: "conversation_update",
		Payload: map[string]interface{}{
			"id":              conversation.ID,
			"customerId":      conversation.CustomerID,
			"customerName":    conversation.CustomerName,
			"customerAvatar":  conversation.CustomerAvatar,
			"lineAccountId":   conversation.LineAccountID,
			"lineAccountName": account.Name,
			"platform":        "line",
			"lastMessage":     msg.Content,
			"lastMessageAt":   message.CreatedAt,
			"unreadCount":     conversation.UnreadCount + 1,
			"status":          conversation.Status,
			"isGroup":         conversation.IsGroup,
			"groupId":         conversation.GroupID,
		},
	})

	log.Printf("Broadcasting conversation update: id=%s, name=%s, avatar=%s",
		conversation.ID, conversation.CustomerName, conversation.CustomerAvatar)

	// Check greeting flow reply first — if matched, skip greeting + bot auto-reply
	flowHandled := false
	if greetingService != nil && msg.Platform == "line" && !msg.IsGroup && msg.Content != "" && msg.Content != "[Image]" && msg.Content != "[Sticker]" {
		flowHandled = greetingService.HandleFlowReply(msg.LineAccountID, msg.LineUserID, conversation.ID, msg.Content)
	}

	// A slip image for a pending deposit is verified (Slip2Go) and answered here
	if greetingService != nil && msg.Platform == "line" && !msg.IsGroup && msg.Content == "[Image]" && msg.ImageURL != "" {
		flowHandled = greetingService.HandleSlipImage("line", msg.LineAccountID, msg.LineUserID, conversation.ID, msg.ImageURL)
	}

	// Send greeting message — for new conversations OR returning customers past cooldown
	// Skip if flow already handled this message (customer replied to a quick reply / imagemap)
	// SendGreeting internally checks cooldown_minutes to decide whether to send
	if !flowHandled && greetingService != nil && msg.Platform == "line" && !msg.IsGroup {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[Greeting] Recovered panic for conversation %s: %v", conversation.ID, r)
				}
			}()
			if err := greetingService.SendGreeting(msg.LineAccountID, msg.LineUserID, conversation.ID); err != nil {
				log.Printf("[Greeting] Failed to send greeting for conversation %s: %v", conversation.ID, err)
			}
		}()
	}

	// Bot auto-reply: check if bot is enabled for this conversation (skip if flow handled)
	if !flowHandled && inboxService != nil && knowledgeService != nil && msg.Content != "" && msg.Content != "[Image]" && msg.Content != "[Sticker]" {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[BotAutoReply] Recovered panic for conversation %s: %v", conversation.ID, r)
				}
			}()
			handleBotAutoReply(ctx, conversation.ID, account, msg.Content, lineService, hub, inboxService, knowledgeService, aiReplyService, aiSettingsService)
		}()
	}

	// Auto-enroll conversation into follow-up flow (if active flow exists for this LINE account)
	if followUpService != nil && msg.Platform == "line" && !msg.IsGroup {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[FollowUp] Recovered panic for conversation %s: %v", conversation.ID, r)
				}
			}()
			if err := followUpService.AutoEnroll(conversation.ID, "line", msg.LineAccountID); err != nil {
				log.Printf("[FollowUp] Auto-enroll skipped for conversation %s: %v", conversation.ID, err)
			}
		}()
	}

	log.Printf("Message processed successfully: %s", msg.MessageID)
	return nil
}

func handleBotAutoReply(ctx context.Context, conversationID string, account *line.LineAccount, customerMessage string, lineService *line.Service, hub *realtime.Hub, inboxService *inbox.Service, knowledgeService *knowledge.Service, aiReplyService *aisettings.AIReplyService, aiSettingsService *aisettings.Service) {
	// Check if keyword bot is enabled for this conversation
	botEnabled, tenantID, err := inboxService.GetBotEnabled(conversationID)
	if err != nil {
		log.Printf("[Bot] Failed to check bot status for conversation %s: %v", conversationID, err)
		return
	}

	keywordMatched := false

	// Step 1: Try keyword match first (if bot_enabled)
	if botEnabled {
		matched, err := knowledgeService.MatchKeywordForChannel(tenantID, customerMessage, "line", account.ID)
		if err != nil {
			log.Printf("[Bot] Failed to match keyword: %v", err)
		}

		if matched != nil {
			keywordMatched = true
			log.Printf("[Bot] Keyword matched! title=%s, sending auto-reply for conversation %s", matched.Title, conversationID)

			if matched.AnswerText != "" {
				replyMsg, err := lineService.SendReply(conversationID, matched.AnswerText)
				if err != nil {
					log.Printf("[Bot] Failed to send text reply: %v", err)
					return
				}
				hub.BroadcastToTenant(tenantID, realtime.Message{
					Type: "new_message",
					Payload: map[string]interface{}{
						"conversationId": conversationID,
						"message":        replyMsg,
					},
				})
			}

			if matched.AnswerImageURL != "" {
				imgMsg, err := lineService.SendImageReply(conversationID, matched.AnswerImageURL)
				if err != nil {
					log.Printf("[Bot] Failed to send image reply: %v", err)
				} else {
					hub.BroadcastToTenant(tenantID, realtime.Message{
						Type: "new_message",
						Payload: map[string]interface{}{
							"conversationId": conversationID,
							"message":        imgMsg,
						},
					})
				}
			}

			lastMsg := matched.AnswerText
			if lastMsg == "" {
				lastMsg = "[Image]"
			}
			hub.BroadcastToTenant(tenantID, realtime.Message{
				Type: "conversation_update",
				Payload: map[string]interface{}{
					"id":            conversationID,
					"lastMessage":   lastMsg,
					"lastMessageAt": time.Now(),
				},
			})
		}
	}

	// Step 2: If keyword didn't match, try AI auto-reply
	if !keywordMatched && aiReplyService != nil && aiSettingsService != nil {
		// Check if AI auto-reply is enabled for this conversation
		aiEnabled, aiTenantID, err := aiSettingsService.GetAIAutoReplyEnabled(conversationID)
		if err != nil {
			log.Printf("[AI Bot] Failed to check AI status for conversation %s: %v", conversationID, err)
			return
		}

		if !aiEnabled {
			return
		}

		if tenantID == "" {
			tenantID = aiTenantID
		}

		log.Printf("[AI Bot] No keyword match, trying AI reply for conversation %s (channel: line/%s)", conversationID, account.ID)

		reply, err := aiReplyService.GenerateReply(ctx, tenantID, "line", account.ID, customerMessage)
		if err != nil {
			log.Printf("[AI Bot] Failed to generate AI reply: %v", err)
			return
		}

		if reply == "" {
			log.Printf("[AI Bot] AI returned empty reply for conversation %s", conversationID)
			return
		}

		log.Printf("[AI Bot] Sending AI reply for conversation %s: %s", conversationID, reply)

		replyMsg, err := lineService.SendReply(conversationID, reply)
		if err != nil {
			log.Printf("[AI Bot] Failed to send AI reply: %v", err)
			return
		}

		hub.BroadcastToTenant(tenantID, realtime.Message{
			Type: "new_message",
			Payload: map[string]interface{}{
				"conversationId": conversationID,
				"message":        replyMsg,
			},
		})

		hub.BroadcastToTenant(tenantID, realtime.Message{
			Type: "conversation_update",
			Payload: map[string]interface{}{
				"id":            conversationID,
				"lastMessage":   reply,
				"lastMessageAt": time.Now(),
			},
		})
	}
}
