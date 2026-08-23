package http

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/ronnakrit/chat-api/internal/modules/aisettings"
	"github.com/ronnakrit/chat-api/internal/modules/channel/facebook"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/channel/telegram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/whatsapp"
	"github.com/ronnakrit/chat-api/internal/modules/inbox"
	"github.com/ronnakrit/chat-api/internal/modules/knowledge"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/realtime"
)

// BotAutoReplyDeps holds all dependencies needed for bot auto-reply logic.
type BotAutoReplyDeps struct {
	InboxService      *inbox.Service
	KnowledgeService  *knowledge.Service
	AIReplyService    *aisettings.AIReplyService
	AISettingsService *aisettings.Service
	LineService       *line.Service
	FacebookService   *facebook.Service
	WhatsappService   *whatsapp.Service
	TelegramService   *telegram.Service
	MessageRepo       *message.Repository
	Hub               *realtime.Hub
}

// NewBotAutoReplyFunc creates the generic bot auto-reply callback used by webhooks.
func NewBotAutoReplyFunc(deps *BotAutoReplyDeps) func(conversationID, tenantID, customerMessage string) {
	return func(conversationID, tenantID, customerMessage string) {
		botEnabled, _, err := deps.InboxService.GetBotEnabled(conversationID)
		if err != nil {
			log.Printf("[Bot] Failed to check bot status: %v", err)
		}

		aiConvEnabled, _, aiConvErr := deps.AISettingsService.GetAIAutoReplyEnabled(conversationID)
		if aiConvErr != nil {
			log.Printf("[AI Bot] Failed to check AI status: %v", aiConvErr)
		}

		if !botEnabled && !aiConvEnabled {
			return
		}

		conv, err := deps.InboxService.GetByID(tenantID, conversationID)
		if err != nil {
			log.Printf("[Bot] Failed to get conversation: %v", err)
			return
		}

		var channelType, channelID string
		switch conv.Platform {
		case "line":
			channelType = "line"
			channelID = conv.LineAccountID
		case "facebook":
			channelType = "facebook"
			channelID = conv.FacebookPageID
		case "whatsapp":
			channelType = "whatsapp"
			channelID = conv.WhatsAppAccountID
			if channelID == "" {
				channelID = conv.WAHAAccountID
			}
		case "telegram":
			channelType = "telegram"
			channelID = conv.TelegramAccountID
		}

		keywordMatched := false

		// Step 1: Try keyword match (if bot_enabled)
		if botEnabled {
			matched, matchErr := deps.KnowledgeService.MatchKeywordForChannel(tenantID, customerMessage, channelType, channelID)
			if matchErr != nil {
				log.Printf("[Bot] Failed to match keyword: %v", matchErr)
			}
			if matched != nil {
				keywordMatched = true
				log.Printf("[Bot] Keyword matched: %s for conversation %s", matched.Title, conversationID)

				switch conv.Platform {
				case "line":
					sendLineBotReply(deps, conversationID, tenantID, matched.AnswerText, matched.AnswerImageURL)
				case "facebook":
					sendFacebookBotReply(deps, conversationID, tenantID, matched.AnswerText, matched.AnswerImageURL)
				case "whatsapp":
					sendWhatsappBotReply(deps, conversationID, tenantID, matched.AnswerText, matched.AnswerImageURL)
				case "telegram":
					sendTelegramBotReply(deps, conversationID, tenantID, matched.AnswerText, matched.AnswerImageURL)
				}
			}
		}

		// Step 2: If keyword didn't match, try AI auto-reply fallback
		if !keywordMatched && aiConvEnabled && deps.AIReplyService != nil {
			log.Printf("[AI Bot] No keyword match, trying AI for conversation %s (channel: %s/%s)", conversationID, channelType, channelID)
			reply, aiErr := deps.AIReplyService.GenerateReply(context.Background(), tenantID, channelType, channelID, customerMessage)
			if aiErr != nil {
				log.Printf("[AI Bot] Failed to generate reply: %v", aiErr)
				return
			}
			if reply == "" {
				return
			}
			log.Printf("[AI Bot] Sending AI reply for conversation %s", conversationID)

			switch conv.Platform {
			case "line":
				sendLineBotReply(deps, conversationID, tenantID, reply, "")
			case "facebook":
				sendFacebookBotReply(deps, conversationID, tenantID, reply, "")
			case "whatsapp":
				sendWhatsappBotReply(deps, conversationID, tenantID, reply, "")
			case "telegram":
				sendTelegramBotReply(deps, conversationID, tenantID, reply, "")
			}
		}
	}
}

func sendLineBotReply(deps *BotAutoReplyDeps, conversationID, tenantID, text, imageURL string) {
	if text != "" {
		replyMsg, sendErr := deps.LineService.SendReply(conversationID, text)
		if sendErr != nil {
			log.Printf("[Bot] LINE send text failed: %v", sendErr)
		} else {
			deps.Hub.BroadcastToTenant(tenantID, realtime.Message{
				Type: "new_message",
				Payload: map[string]interface{}{
					"conversationId": conversationID,
					"message":        replyMsg,
				},
			})
		}
	}
	if imageURL != "" {
		imgMsg, sendErr := deps.LineService.SendImageReply(conversationID, imageURL)
		if sendErr == nil {
			deps.Hub.BroadcastToTenant(tenantID, realtime.Message{
				Type: "new_message",
				Payload: map[string]interface{}{
					"conversationId": conversationID,
					"message":        imgMsg,
				},
			})
		}
	}
}

func sendWhatsappBotReply(deps *BotAutoReplyDeps, conversationID, tenantID, text, imageURL string) {
	// whatsapp.Service.SendMessage/SendImageMessage already persist the message
	// to the DB internally, so we don't save it again here.
	if text != "" {
		msg, sendErr := deps.WhatsappService.SendMessage(conversationID, text)
		if sendErr != nil {
			log.Printf("[Bot] WhatsApp send text failed: %v", sendErr)
		} else {
			deps.Hub.BroadcastToTenant(tenantID, realtime.Message{
				Type: "new_message",
				Payload: map[string]interface{}{
					"conversationId": conversationID,
					"message":        msg,
				},
			})
		}
	}
	if imageURL != "" {
		imgMsg, sendErr := deps.WhatsappService.SendImageMessage(conversationID, imageURL, "")
		if sendErr != nil {
			log.Printf("[Bot] WhatsApp send image failed: %v", sendErr)
		} else {
			deps.Hub.BroadcastToTenant(tenantID, realtime.Message{
				Type: "new_message",
				Payload: map[string]interface{}{
					"conversationId": conversationID,
					"message":        imgMsg,
				},
			})
		}
	}
}

func sendTelegramBotReply(deps *BotAutoReplyDeps, conversationID, tenantID, text, imageURL string) {
	if text != "" {
		if sendErr := deps.TelegramService.SendMessageByConversation(conversationID, text); sendErr != nil {
			log.Printf("[Bot] Telegram send text failed: %v", sendErr)
		} else {
			botMsg, dbErr := deps.MessageRepo.CreateBotMessage(uuid.New().String(), conversationID, text, time.Now())
			if dbErr != nil {
				log.Printf("[Bot] Failed to save bot message: %v", dbErr)
			} else {
				deps.Hub.BroadcastToTenant(tenantID, realtime.Message{
					Type: "new_message",
					Payload: map[string]interface{}{
						"conversationId": conversationID,
						"message":        botMsg,
					},
				})
			}
		}
	}
	if imageURL != "" {
		if sendErr := deps.TelegramService.SendPhotoByConversation(conversationID, imageURL, ""); sendErr != nil {
			log.Printf("[Bot] Telegram send image failed: %v", sendErr)
		} else {
			imgMsg, dbErr := deps.MessageRepo.CreateBotImageMessage(uuid.New().String(), conversationID, "[Image]", imageURL, time.Now())
			if dbErr != nil {
				log.Printf("[Bot] Failed to save bot image message: %v", dbErr)
			} else {
				deps.Hub.BroadcastToTenant(tenantID, realtime.Message{
					Type: "new_message",
					Payload: map[string]interface{}{
						"conversationId": conversationID,
						"message":        imgMsg,
					},
				})
			}
		}
	}
}

func sendFacebookBotReply(deps *BotAutoReplyDeps, conversationID, tenantID, text, imageURL string) {
	if text != "" {
		if sendErr := deps.FacebookService.SendMessage(conversationID, text); sendErr != nil {
			log.Printf("[Bot] Facebook send text failed: %v", sendErr)
		} else {
			botMsg, dbErr := deps.MessageRepo.CreateBotMessage(uuid.New().String(), conversationID, text, time.Now())
			if dbErr != nil {
				log.Printf("[Bot] Failed to save bot message: %v", dbErr)
			} else {
				deps.Hub.BroadcastToTenant(tenantID, realtime.Message{
					Type: "new_message",
					Payload: map[string]interface{}{
						"conversationId": conversationID,
						"message":        botMsg,
					},
				})
			}
		}
	}
	if imageURL != "" {
		if sendErr := deps.FacebookService.SendImageMessage(conversationID, imageURL, ""); sendErr != nil {
			log.Printf("[Bot] Facebook send image failed: %v", sendErr)
		} else {
			imgMsg, dbErr := deps.MessageRepo.CreateBotImageMessage(uuid.New().String(), conversationID, "[Image]", imageURL, time.Now())
			if dbErr != nil {
				log.Printf("[Bot] Failed to save bot image message: %v", dbErr)
			} else {
				deps.Hub.BroadcastToTenant(tenantID, realtime.Message{
					Type: "new_message",
					Payload: map[string]interface{}{
						"conversationId": conversationID,
						"message":        imgMsg,
					},
				})
			}
		}
	}
}
