package message

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/channel/facebook"
	"github.com/ronnakrit/chat-api/internal/modules/channel/instagram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/channel/telegram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/tiktokshop"
	"github.com/ronnakrit/chat-api/internal/modules/channel/wasender"
	"github.com/ronnakrit/chat-api/internal/modules/channel/whatsapp"
	"github.com/ronnakrit/chat-api/internal/realtime"
)

type Service struct {
	repo              *Repository
	lineService       *line.Service
	whatsappService   *whatsapp.Service
	wasenderService   *wasender.Service
	tiktokshopService *tiktokshop.Service
	facebookService   *facebook.Service
	instagramService  *instagram.Service
	telegramService   *telegram.Service
	hub               *realtime.Hub
}

func NewService(repo *Repository, lineService *line.Service, whatsappService *whatsapp.Service, wasenderService *wasender.Service, tiktokshopService *tiktokshop.Service, facebookService *facebook.Service, instagramService *instagram.Service, telegramService *telegram.Service, hub *realtime.Hub) *Service {
	return &Service{
		repo:              repo,
		lineService:       lineService,
		whatsappService:   whatsappService,
		wasenderService:   wasenderService,
		tiktokshopService: tiktokshopService,
		facebookService:   facebookService,
		instagramService:  instagramService,
		telegramService:   telegramService,
		hub:               hub,
	}
}

func (s *Service) List(tenantID, conversationID string) ([]*Message, error) {
	return s.repo.List(tenantID, conversationID)
}

func (s *Service) Send(tenantID, conversationID, content, imageURL, platform, senderName string) (*Message, error) {
	var msg *Message

	if platform == "whatsapp" {
		// Send via WhatsApp (Meta)
		var message *whatsapp.Message
		var err error
		if imageURL != "" {
			message, err = s.whatsappService.SendImageMessage(conversationID, imageURL, content)
		} else {
			message, err = s.whatsappService.SendMessage(conversationID, content)
		}
		if err != nil {
			return nil, err
		}
		msg = &Message{
			ID:             message.ID,
			ConversationID: message.ConversationID,
			Content:        message.Content,
			ImageURL:       message.ImageURL,
			Sender:         message.Sender,
			SenderName:     senderName,
			Status:         message.Status,
			Timestamp:      message.CreatedAt,
		}
	} else if platform == "wasender" {
		// Send via WaSender API
		message, err := s.wasenderService.SendMessageByConversation(conversationID, content, imageURL)
		if err != nil {
			return nil, err
		}
		msg = &Message{
			ID:             message.ID,
			ConversationID: message.ConversationID,
			Content:        message.Content,
			ImageURL:       message.ImageURL,
			Sender:         message.Sender,
			SenderName:     senderName,
			Status:         message.Status,
			Timestamp:      message.CreatedAt,
		}
	} else if platform == "tiktokshop" {
		// Send via TikTok Shop API
		err := s.tiktokshopService.SendMessage(conversationID, content)
		if err != nil {
			return nil, err
		}
		// Create message record manually since TikTok API doesn't return message details
		msg = &Message{
			ID:             generateUUID(),
			ConversationID: conversationID,
			Content:        content,
			Sender:         "agent",
			SenderName:     senderName,
			Status:         "sent",
			Timestamp:      timeNow(),
		}
		// Save to database
		s.repo.CreateWithSenderName(msg)
	} else if platform == "facebook" {
		// Send via Facebook Messenger API
		var err error
		if imageURL != "" {
			err = s.facebookService.SendImageMessage(conversationID, imageURL, content)
		} else {
			err = s.facebookService.SendMessage(conversationID, content)
		}
		if err != nil {
			return nil, err
		}
		// Create message record manually
		msg = &Message{
			ID:             generateUUID(),
			ConversationID: conversationID,
			Content:        content,
			ImageURL:       imageURL,
			Sender:         "agent",
			SenderName:     senderName,
			Status:         "sent",
			Timestamp:      timeNow(),
		}
		// Save to database
		s.repo.CreateWithSenderName(msg)
	} else if platform == "instagram" {
		// Send via Instagram Messaging API
		if err := s.instagramService.SendMessageByConversation(conversationID, content, imageURL); err != nil {
			return nil, err
		}
		msg = &Message{
			ID:             generateUUID(),
			ConversationID: conversationID,
			Content:        content,
			ImageURL:       imageURL,
			Sender:         "agent",
			SenderName:     senderName,
			Status:         "sent",
			Timestamp:      timeNow(),
		}
		s.repo.CreateWithSenderName(msg)
	} else if platform == "telegram" {
		// Send via Telegram Bot API
		var err error
		if imageURL != "" {
			err = s.telegramService.SendPhotoByConversation(conversationID, imageURL, content)
		} else {
			err = s.telegramService.SendMessageByConversation(conversationID, content)
		}
		if err != nil {
			return nil, err
		}
		// Create message record manually
		msg = &Message{
			ID:             generateUUID(),
			ConversationID: conversationID,
			Content:        content,
			ImageURL:       imageURL,
			Sender:         "agent",
			SenderName:     senderName,
			Status:         "sent",
			Timestamp:      timeNow(),
		}
		// Save to database
		s.repo.CreateWithSenderName(msg)
	} else {
		// Send via LINE (default)
		var message *line.Message
		var err error
		if imageURL != "" {
			message, err = s.lineService.SendImageReply(conversationID, imageURL)
		} else {
			message, err = s.lineService.SendReply(conversationID, content)
		}
		if err != nil {
			return nil, err
		}
		msg = &Message{
			ID:             message.ID,
			ConversationID: message.ConversationID,
			Content:        message.Content,
			ImageURL:       message.ImageURL,
			Sender:         message.Sender,
			SenderName:     senderName,
			Status:         message.Status,
			Timestamp:      message.CreatedAt,
		}
		// Update sender_name in database for LINE messages
		s.repo.UpdateSenderName(msg.ID, senderName)
	}

	// Broadcast to WebSocket clients
	s.hub.BroadcastToTenant(tenantID, realtime.Message{
		Type: "new_message",
		Payload: map[string]interface{}{
			"conversationId": conversationID,
			"message":        msg,
		},
	})

	return msg, nil
}

func generateUUID() string {
	return uuid.New().String()
}

func timeNow() time.Time {
	return time.Now()
}
