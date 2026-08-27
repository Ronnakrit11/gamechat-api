package broadcast

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/line/line-bot-sdk-go/v7/linebot"
	"github.com/ronnakrit/chat-api/internal/modules/channel/facebook"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/channel/telegram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/waha"
	"github.com/ronnakrit/chat-api/internal/modules/channel/whatsapp"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/modules/tag"
	"github.com/ronnakrit/chat-api/internal/realtime"
)

// facebookMessagingWindow is Meta's standard messaging window: a page may only
// send a customer a regular message within 24 hours of that customer's last
// message. Outside this window, sends are rejected by the Graph API.
const facebookMessagingWindow = 24 * time.Hour

type Service struct {
	repo            *Repository
	tagService      *tag.Service
	lineService     *line.Service
	facebookService *facebook.Service
	whatsappService *whatsapp.Service
	wahaService     *waha.Service
	telegramService *telegram.Service
	messageRepo     *message.Repository
	hub             *realtime.Hub
}

func NewService(
	repo *Repository,
	tagService *tag.Service,
	lineService *line.Service,
	facebookService *facebook.Service,
	whatsappService *whatsapp.Service,
	wahaService *waha.Service,
	telegramService *telegram.Service,
	messageRepo *message.Repository,
	hub *realtime.Hub,
) *Service {
	return &Service{
		repo:            repo,
		tagService:      tagService,
		lineService:     lineService,
		facebookService: facebookService,
		whatsappService: whatsappService,
		wahaService:     wahaService,
		telegramService: telegramService,
		messageRepo:     messageRepo,
		hub:             hub,
	}
}

func isFacebookEligible(lastCustomerMessageAt *time.Time) bool {
	if lastCustomerMessageAt == nil {
		return false
	}
	return time.Since(*lastCustomerMessageAt) < facebookMessagingWindow
}

// isAllTag reports whether a broadcast request targets every customer instead
// of one specific tag. The frontend sends the "all" sentinel for this.
func isAllTag(tagID string) bool {
	return tagID == "" || tagID == "all"
}

// normalizedTagID converts the "all" sentinel to "" so callers persisting a
// history row never write the literal string "all" into the tag_id UUID column.
func normalizedTagID(tagID string) string {
	if isAllTag(tagID) {
		return ""
	}
	return tagID
}

func (s *Service) BroadcastByTag(tenantID string, req *BroadcastRequest) (*BroadcastResult, error) {
	var users []tag.BroadcastTarget
	var err error
	if isAllTag(req.TagID) {
		users, err = s.tagService.GetLineUserIDsAll(tenantID)
	} else {
		users, err = s.tagService.GetLineUserIDsByTag(req.TagID, tenantID)
	}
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
		ChannelType:   "line",
		ChannelID:     req.LineAccountID,
		ChannelName:   lineAccount.Name,
		TagID:         normalizedTagID(req.TagID),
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

// GetAudience previews who a broadcast to this tag+channel would actually reach,
// before sending. For Facebook it flags each conversation as eligible/ineligible
// based on the 24-hour messaging window; other channels have no such window.
func (s *Service) GetAudience(tenantID, tagID, channelType, channelID string) ([]*AudienceMember, error) {
	var targets []tag.ChannelBroadcastTarget
	var err error
	if isAllTag(tagID) {
		targets, err = s.tagService.GetBroadcastTargetsAll(tenantID, channelType)
	} else {
		targets, err = s.tagService.GetBroadcastTargetsByTag(tagID, tenantID, channelType)
	}
	if err != nil {
		return nil, err
	}

	members := make([]*AudienceMember, 0, len(targets))
	for _, t := range targets {
		if channelID != "" && t.AccountID != channelID {
			continue
		}
		member := &AudienceMember{
			ConversationID:        t.ConversationID,
			CustomerName:          t.CustomerName,
			LastCustomerMessageAt: t.LastCustomerMessageAt,
			Eligible:              true,
		}
		if channelType == "facebook" {
			member.Eligible = isFacebookEligible(t.LastCustomerMessageAt)
			if t.LastCustomerMessageAt != nil {
				hrs := time.Since(*t.LastCustomerMessageAt).Hours()
				member.HoursSinceLastMessage = &hrs
			}
		}
		members = append(members, member)
	}

	return members, nil
}

// resolveChannelName looks up the display name of a connected channel account,
// for denormalizing into broadcast history rows.
func (s *Service) resolveChannelName(channelType, channelID string) string {
	switch channelType {
	case "facebook":
		if p, err := s.facebookService.GetByID(channelID); err == nil {
			return p.Name
		}
	case "whatsapp":
		if a, err := s.whatsappService.GetByID(channelID); err == nil {
			return a.Name
		}
		if s.wahaService != nil {
			if a, err := s.wahaService.GetByID(channelID); err == nil {
				return a.Name
			}
		}
	case "telegram":
		if a, err := s.telegramService.GetByID(channelID); err == nil {
			return a.Name
		}
	}
	return ""
}

// BroadcastByChannel sends a tag-targeted broadcast on facebook/whatsapp/telegram.
// Facebook recipients outside the 24-hour messaging window are skipped and
// counted separately rather than treated as failures.
func (s *Service) BroadcastByChannel(tenantID string, req *BroadcastRequest) (*BroadcastResult, error) {
	var targets []tag.ChannelBroadcastTarget
	var err error
	if isAllTag(req.TagID) {
		targets, err = s.tagService.GetBroadcastTargetsAll(tenantID, req.ChannelType)
	} else {
		targets, err = s.tagService.GetBroadcastTargetsByTag(req.TagID, tenantID, req.ChannelType)
	}
	if err != nil {
		return nil, err
	}

	var filtered []tag.ChannelBroadcastTarget
	for _, t := range targets {
		if t.AccountID == req.ChannelID {
			filtered = append(filtered, t)
		}
	}

	result := &BroadcastResult{
		TotalUsers: len(filtered),
		SentAt:     time.Now(),
	}

	for _, t := range filtered {
		if req.ChannelType == "facebook" && !isFacebookEligible(t.LastCustomerMessageAt) {
			result.OutsideWindowCount++
			continue
		}

		var sendErr error
		switch req.ChannelType {
		case "facebook":
			if req.MessageType == "template" {
				sendErr = s.facebookService.SendTemplateMessage(t.ConversationID, req.ImageURL, req.TemplateTitle, req.TemplateSubtitle, req.TemplateButtonText, req.TemplateButtonURL)
			} else if req.ImageURL != "" {
				sendErr = s.facebookService.SendImageMessage(t.ConversationID, req.ImageURL, req.Message)
			} else {
				sendErr = s.facebookService.SendMessage(t.ConversationID, req.Message)
			}
		case "whatsapp":
			if req.ImageURL != "" {
				_, sendErr = s.whatsappService.SendImageMessage(t.ConversationID, req.ImageURL, req.Message)
			} else {
				_, sendErr = s.whatsappService.SendMessage(t.ConversationID, req.Message)
			}
		case "telegram":
			if req.ImageURL != "" {
				sendErr = s.telegramService.SendPhotoByConversation(t.ConversationID, req.ImageURL, req.Message)
			} else {
				sendErr = s.telegramService.SendMessageByConversation(t.ConversationID, req.Message)
			}
		default:
			sendErr = fmt.Errorf("unsupported channel type: %s", req.ChannelType)
		}

		if sendErr != nil {
			log.Printf("[Broadcast] failed to send to conversation %s (%s): %v", t.ConversationID, req.ChannelType, sendErr)
			result.FailedCount++
			continue
		}

		result.SuccessCount++

		msgContent := req.Message
		if req.MessageType == "template" {
			msgContent = req.TemplateTitle
			if req.TemplateSubtitle != "" {
				msgContent += "\n" + req.TemplateSubtitle
			}
		}
		msg := &message.Message{
			ID:             uuid.New().String(),
			ConversationID: t.ConversationID,
			Content:        msgContent,
			ImageURL:       req.ImageURL,
			Sender:         "agent",
			Status:         "sent",
			Timestamp:      time.Now(),
		}
		if err := s.messageRepo.Create(msg); err != nil {
			log.Printf("[Broadcast] failed to save message for conversation %s: %v", t.ConversationID, err)
		} else {
			s.hub.BroadcastToTenant(tenantID, realtime.Message{
				Type: "new_message",
				Payload: map[string]interface{}{
					"conversationId": t.ConversationID,
					"message":        msg,
				},
			})
		}
	}

	historyMessage := req.Message
	historyMessageType := req.MessageType
	if historyMessageType == "" {
		historyMessageType = "text"
	}
	if historyMessageType == "template" {
		historyMessage = req.TemplateTitle
	}

	history := &BroadcastHistory{
		ID:           uuid.New().String(),
		TenantID:     tenantID,
		ChannelType:  req.ChannelType,
		ChannelID:    req.ChannelID,
		ChannelName:  s.resolveChannelName(req.ChannelType, req.ChannelID),
		TagID:        normalizedTagID(req.TagID),
		Message:      historyMessage,
		MessageType:  historyMessageType,
		ImageURL:     req.ImageURL,
		TotalUsers:   result.TotalUsers,
		SuccessCount: result.SuccessCount,
		FailedCount:  result.FailedCount,
		CreatedAt:    result.SentAt,
	}
	if err := s.repo.Create(history); err != nil {
		log.Printf("Failed to save broadcast history: %v", err)
	}

	return result, nil
}

// ListHistoryByChannel returns broadcast history for a specific facebook/whatsapp/telegram account.
func (s *Service) ListHistoryByChannel(tenantID, channelType, channelID string, limit, offset int) ([]*BroadcastHistory, int, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	histories, err := s.repo.ListByChannel(tenantID, channelType, channelID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountByChannel(tenantID, channelType, channelID)
	if err != nil {
		return nil, 0, err
	}

	return histories, total, nil
}
