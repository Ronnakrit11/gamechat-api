package broadcast

import (
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/line/line-bot-sdk-go/v7/linebot"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/modules/tag"
	"github.com/ronnakrit/chat-api/internal/realtime"
)

type Service struct {
	repo        *Repository
	tagService  *tag.Service
	lineService *line.Service
	messageRepo *message.Repository
	hub         *realtime.Hub
}

func NewService(repo *Repository, tagService *tag.Service, lineService *line.Service, messageRepo *message.Repository, hub *realtime.Hub) *Service {
	return &Service{
		repo:        repo,
		tagService:  tagService,
		lineService: lineService,
		messageRepo: messageRepo,
		hub:         hub,
	}
}

func (s *Service) BroadcastByTag(tenantID string, req *BroadcastRequest) (*BroadcastResult, error) {
	users, err := s.tagService.GetLineUserIDsByTag(req.TagID, tenantID)
	if err != nil {
		return nil, err
	}

	if len(users) == 0 {
		return &BroadcastResult{
			TotalUsers:   0,
			SuccessCount: 0,
			FailedCount:  0,
			SentAt:       time.Now(),
		}, nil
	}

	lineAccount, err := s.lineService.GetByIDWithSecret(req.LineAccountID)
	if err != nil {
		return nil, err
	}

	bot, err := linebot.New(lineAccount.ChannelSecret, lineAccount.AccessToken)
	if err != nil {
		return nil, err
	}

	// Filter users by selected LINE account first
	var filteredUsers []tag.BroadcastTarget
	for _, user := range users {
		if user.LineAccountID == req.LineAccountID {
			filteredUsers = append(filteredUsers, user)
		}
	}

	result := &BroadcastResult{
		TotalUsers: len(filteredUsers),
		SentAt:     time.Now(),
	}

	for _, user := range filteredUsers {

		var messages []linebot.SendingMessage
		var messageContent string

		if req.MessageType == "flex" && req.FlexJSON != "" {
			// Parse and send Flex Message
			flexContainer, err := linebot.UnmarshalFlexMessageJSON([]byte(req.FlexJSON))
			if err != nil {
				log.Printf("Failed to parse flex JSON: %v", err)
				result.FailedCount++
				continue
			}
			flexMessage := linebot.NewFlexMessage("Broadcast Message", flexContainer)
			messages = append(messages, flexMessage)
			messageContent = "[Flex Message]"
		} else {
			// Send text message
			if req.Message != "" {
				messages = append(messages, linebot.NewTextMessage(req.Message))
				messageContent = req.Message
			}
			if req.ImageURL != "" {
				messages = append(messages, linebot.NewImageMessage(req.ImageURL, req.ImageURL))
			}
		}

		if len(messages) == 0 {
			continue
		}

		_, err := bot.PushMessage(user.LineUserID, messages...).Do()
		if err != nil {
			log.Printf("Failed to send broadcast to user %s: %v", user.LineUserID, err)
			result.FailedCount++
		} else {
			result.SuccessCount++

			// Save message to conversation
			msg := &message.Message{
				ID:             uuid.New().String(),
				ConversationID: user.ConversationID,
				Content:        messageContent,
				ImageURL:       req.ImageURL,
				Sender:         "agent",
				Status:         "sent",
				Timestamp:      time.Now(),
			}
			if err := s.messageRepo.Create(msg); err != nil {
				log.Printf("Failed to save broadcast message: %v", err)
			} else {
				// Broadcast to WebSocket
				s.hub.BroadcastToTenant(tenantID, realtime.Message{
					Type: "new_message",
					Payload: map[string]interface{}{
						"conversationId": user.ConversationID,
						"message":        msg,
					},
				})
			}
		}
	}

	// Save broadcast history
	history := &BroadcastHistory{
		ID:            uuid.New().String(),
		TenantID:      tenantID,
		LineAccountID: req.LineAccountID,
		TagID:         req.TagID,
		Message:       req.Message,
		MessageType:   req.MessageType,
		FlexJSON:      req.FlexJSON,
		ImageURL:      req.ImageURL,
		TotalUsers:    result.TotalUsers,
		SuccessCount:  result.SuccessCount,
		FailedCount:   result.FailedCount,
		CreatedAt:     result.SentAt,
	}
	if history.MessageType == "" {
		history.MessageType = "text"
	}
	if err := s.repo.Create(history); err != nil {
		log.Printf("Failed to save broadcast history: %v", err)
	}

	return result, nil
}

// ListHistory returns broadcast history for a tenant
func (s *Service) ListHistory(tenantID string, limit, offset int) ([]*BroadcastHistory, int, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	histories, err := s.repo.ListByTenant(tenantID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountByTenant(tenantID)
	if err != nil {
		return nil, 0, err
	}

	return histories, total, nil
}

// ListHistoryByLineAccount returns broadcast history for a specific LINE account
func (s *Service) ListHistoryByLineAccount(tenantID, lineAccountID string, limit, offset int) ([]*BroadcastHistory, int, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	histories, err := s.repo.ListByLineAccount(tenantID, lineAccountID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountByLineAccount(tenantID, lineAccountID)
	if err != nil {
		return nil, 0, err
	}

	return histories, total, nil
}

// GetLineAccountQuotas returns quota information for all LINE accounts
func (s *Service) GetLineAccountQuotas(tenantID string) ([]*LineAccountQuota, error) {
	accounts, err := s.lineService.ListByTenantID(tenantID)
	if err != nil {
		return nil, err
	}
	return s.getQuotasForAccounts(accounts)
}

// GetLineAccountQuotasByUserID returns quota information for LINE accounts owned by a specific user
func (s *Service) GetLineAccountQuotasByUserID(userID string) ([]*LineAccountQuota, error) {
	accounts, err := s.lineService.ListByUserID(userID)
	if err != nil {
		return nil, err
	}
	return s.getQuotasForAccounts(accounts)
}

// getQuotasForAccounts is a helper function to get quotas for a list of accounts
func (s *Service) getQuotasForAccounts(accounts []*line.LineAccount) ([]*LineAccountQuota, error) {
	var quotas []*LineAccountQuota
	for _, account := range accounts {
		// Get full account with access token
		fullAccount, err := s.lineService.GetByIDWithSecret(account.ID)
		if err != nil {
			continue
		}

		client := line.NewClient(fullAccount.AccessToken)

		quota := &LineAccountQuota{
			ID:         account.ID,
			Name:       account.Name,
			QuotaType:  "unknown",
			TotalQuota: -1,
			UsedQuota:  0,
			Remaining:  -1,
		}

		// Get quota
		msgQuota, err := client.GetMessageQuota()
		if err == nil {
			quota.QuotaType = msgQuota.Type
			quota.TotalQuota = msgQuota.Value
		}

		// Get consumption
		consumption, err := client.GetMessageQuotaConsumption()
		if err == nil {
			quota.UsedQuota = consumption.TotalUsage
			if quota.TotalQuota > 0 {
				quota.Remaining = quota.TotalQuota - quota.UsedQuota
				if quota.Remaining < 0 {
					quota.Remaining = 0
				}
			}
		}

		quotas = append(quotas, quota)
	}

	return quotas, nil
}
