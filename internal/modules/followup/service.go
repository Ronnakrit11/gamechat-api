package followup

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/channel/telegram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/waha"
	"github.com/ronnakrit/chat-api/internal/modules/channel/whatsapp"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/realtime"
)

type Service struct {
	repo            *Repository
	lineService     *line.Service
	whatsappRepo    *whatsapp.Repository
	wahaRepo        *waha.Repository
	wahaService     *waha.Service
	telegramRepo    *telegram.Repository
	telegramManager *telegram.TelegramManager
	messageRepo     *message.Repository
	hub             *realtime.Hub
}

func NewService(repo *Repository, lineService *line.Service, messageRepo *message.Repository, hub *realtime.Hub) *Service {
	return &Service{
		repo:        repo,
		lineService: lineService,
		messageRepo: messageRepo,
		hub:         hub,
	}
}

func (s *Service) SetWhatsappRepository(repo *whatsapp.Repository) {
	s.whatsappRepo = repo
}

func (s *Service) SetWahaChannel(repo *waha.Repository, service *waha.Service) {
	s.wahaRepo = repo
	s.wahaService = service
}

func (s *Service) SetTelegramChannel(repo *telegram.Repository, manager *telegram.TelegramManager) {
	s.telegramRepo = repo
	s.telegramManager = manager
}

// --- Flow CRUD ---

func (s *Service) CreateFlow(flow *FollowUpFlow) (*FollowUpFlow, error) {
	flow.ID = uuid.New().String()
	if err := s.repo.CreateFlow(flow); err != nil {
		return nil, err
	}
	return s.repo.GetFlow(flow.TenantID, flow.ID)
}

func (s *Service) ListFlows(tenantID string) ([]*FollowUpFlow, error) {
	return s.repo.ListFlows(tenantID)
}

func (s *Service) GetFlow(tenantID, id string) (*FollowUpFlow, error) {
	return s.repo.GetFlow(tenantID, id)
}

func (s *Service) UpdateFlow(flow *FollowUpFlow) (*FollowUpFlow, error) {
	if err := s.repo.UpdateFlow(flow); err != nil {
		return nil, err
	}
	return s.repo.GetFlow(flow.TenantID, flow.ID)
}

func (s *Service) DeleteFlow(tenantID, id string) error {
	return s.repo.DeleteFlow(tenantID, id)
}

// --- Auto Enrollment ---

// AutoEnroll automatically enrolls a conversation into the default follow-up flow
// for the given channel account. Skips if no active flow exists or if already enrolled.
func (s *Service) AutoEnroll(conversationID, channelType, accountID string) error {
	// Check if already enrolled in any active follow-up
	existing, err := s.repo.GetFollowUp(conversationID)
	if err == nil && existing != nil && existing.IsActive {
		// Already enrolled and active — skip
		return nil
	}

	// Find default active flow for this channel account
	flow, err := s.repo.GetDefaultFlowForChannel(channelType, accountID)
	if err != nil {
		// No active flow — not an error, just skip
		return nil
	}

	fu := &ConversationFollowUp{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		FlowID:         flow.ID,
		PaymentStatus:  "pending",
		PushCount:      0,
		IsActive:       true,
	}
	if err := s.repo.UpsertFollowUp(fu); err != nil {
		return fmt.Errorf("failed to auto-enroll: %w", err)
	}

	log.Printf("[FollowUp] Auto-enrolled conversation %s into flow %s (%s)", conversationID, flow.ID, flow.Name)
	return nil
}

// --- Payment Status ---

func (s *Service) GetPaymentStatus(conversationID string) (*ConversationFollowUp, error) {
	return s.repo.GetFollowUp(conversationID)
}

func (s *Service) SetPaymentStatus(conversationID, status string) error {
	if status == "paid" {
		return s.repo.SetPaymentStatus(conversationID, "paid")
	}

	// status == "pending" — find or create follow-up, using the conversation's own channel
	channelType, accountID, err := s.repo.GetConversationChannel(conversationID)
	if err != nil {
		return fmt.Errorf("failed to resolve conversation channel: %w", err)
	}

	flow, err := s.repo.GetDefaultFlowForChannel(channelType, accountID)
	if err != nil {
		return fmt.Errorf("no active follow-up flow for this channel account: %w", err)
	}

	fu := &ConversationFollowUp{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		FlowID:         flow.ID,
		PaymentStatus:  "pending",
		PushCount:      0,
		IsActive:       true,
	}
	return s.repo.UpsertFollowUp(fu)
}

// --- Background Worker ---

func (s *Service) ProcessPendingPushes() {
	now := time.Now()
	currentHour := now.Hour()

	pushes, err := s.repo.GetPendingPushes(currentHour)
	if err != nil {
		log.Printf("[FollowUp] Failed to get pending pushes: %v", err)
		return
	}

	if len(pushes) == 0 {
		log.Printf("[FollowUp] No pending pushes at hour %d", currentHour)
		return
	}

	log.Printf("[FollowUp] Processing %d pending pushes", len(pushes))

	for _, p := range pushes {
		var sendErr error
		switch p.ChannelType {
		case "whatsapp":
			sendErr = s.pushWhatsapp(p)
		case "telegram":
			sendErr = s.pushTelegram(p)
		default:
			sendErr = s.pushLine(p)
		}
		if sendErr != nil {
			log.Printf("[FollowUp] Failed to push to conversation %s (%s): %v", p.ConversationID, p.ChannelType, sendErr)
			continue
		}

		newCount := p.PushCount + 1
		pushTime := time.Now()

		// Save message to DB
		msgID := uuid.New().String()
		content := p.MessageText
		if content == "" {
			content = "[Image]"
		}
		msg := &message.Message{
			ID:             msgID,
			ConversationID: p.ConversationID,
			Content:        content,
			ImageURL:       p.ImageURL,
			Sender:         "agent",
			Status:         "sent",
			Timestamp:      pushTime,
		}
		if err := s.messageRepo.Create(msg); err != nil {
			log.Printf("[FollowUp] Failed to save message: %v", err)
		}

		// Broadcast to WebSocket
		// Get tenant_id from conversation
		var tenantID string
		s.repo.db.DB.QueryRow(`SELECT tenant_id FROM conversations WHERE id = $1`, p.ConversationID).Scan(&tenantID)
		if tenantID != "" {
			s.hub.BroadcastToTenant(tenantID, realtime.Message{
				Type: "new_message",
				Payload: map[string]interface{}{
					"conversationId": p.ConversationID,
					"message":        msg,
				},
			})
		}

		// Update push count
		if err := s.repo.UpdatePushResult(p.FollowUpID, newCount, pushTime); err != nil {
			log.Printf("[FollowUp] Failed to update push result: %v", err)
		}

		// Deactivate if max pushes reached
		if newCount >= p.MaxPushes {
			s.repo.DeactivateFollowUp(p.FollowUpID)
			log.Printf("[FollowUp] Max pushes reached for follow-up %s, deactivated", p.FollowUpID)
		}

		log.Printf("[FollowUp] Pushed message %d/%d to conversation %s", newCount, p.MaxPushes, p.ConversationID)
	}
}

// pushLine sends a follow-up push via LINE. A failed image send is logged but not
// treated as a hard failure (the text portion, if any, already went out).
func (s *Service) pushLine(p *PendingPush) error {
	account, err := s.lineService.GetByIDWithSecret(p.LineAccountID)
	if err != nil {
		return fmt.Errorf("get LINE account: %w", err)
	}
	client := line.NewClient(account.AccessToken)

	if p.MessageText != "" {
		if err := client.PushMessage(p.CustomerID, p.MessageText); err != nil {
			return err
		}
	}
	if p.ImageURL != "" {
		if err := client.PushImageMessage(p.CustomerID, p.ImageURL); err != nil {
			log.Printf("[FollowUp] Failed to push LINE image to %s: %v", p.CustomerID, err)
		}
	}
	return nil
}

// pushWhatsapp sends a follow-up push via WhatsApp — either the official Business API
// or a WAHA (QR-scan) account, depending on which account id the flow was created against.
func (s *Service) pushWhatsapp(p *PendingPush) error {
	if p.WahaAccountID != "" {
		return s.pushWaha(p)
	}
	if s.whatsappRepo == nil {
		return fmt.Errorf("whatsapp not configured")
	}
	account, err := s.whatsappRepo.GetByIDWithSecret(p.WhatsappAccountID)
	if err != nil {
		return fmt.Errorf("get WhatsApp account: %w", err)
	}
	client := whatsapp.NewClient(account.AccessToken, account.PhoneNumberID)

	if p.MessageText != "" {
		if _, err := client.SendTextMessage(p.CustomerID, p.MessageText); err != nil {
			return err
		}
	}
	if p.ImageURL != "" {
		if _, err := client.SendImageMessage(p.CustomerID, p.ImageURL, ""); err != nil {
			log.Printf("[FollowUp] Failed to push WhatsApp image to %s: %v", p.CustomerID, err)
		}
	}
	return nil
}

// pushWaha sends a follow-up push via a WAHA (QR-scan) WhatsApp account.
func (s *Service) pushWaha(p *PendingPush) error {
	if s.wahaService == nil {
		return fmt.Errorf("waha not configured")
	}
	if p.MessageText != "" {
		if err := s.wahaService.SendMessage(p.WahaAccountID, p.CustomerID, p.MessageText); err != nil {
			return err
		}
	}
	if p.ImageURL != "" {
		if err := s.wahaService.SendImage(p.WahaAccountID, p.CustomerID, p.ImageURL, ""); err != nil {
			log.Printf("[FollowUp] Failed to push WAHA image to %s: %v", p.CustomerID, err)
		}
	}
	return nil
}

// pushTelegram sends a follow-up push via Telegram (MTProto). Image sending isn't
// implemented at the MTProto layer, so the image URL is sent as a text message.
func (s *Service) pushTelegram(p *PendingPush) error {
	if s.telegramRepo == nil || s.telegramManager == nil {
		return fmt.Errorf("telegram not configured")
	}
	if !p.ChatID.Valid {
		return fmt.Errorf("missing chat id for telegram conversation %s", p.ConversationID)
	}
	if _, err := s.telegramRepo.GetByID(p.TelegramAccountID); err != nil {
		return fmt.Errorf("get Telegram account: %w", err)
	}

	if p.MessageText != "" {
		if err := s.telegramManager.SendMessage(p.TelegramAccountID, p.ChatID.Int64, 0, p.MessageText); err != nil {
			return err
		}
	}
	if p.ImageURL != "" {
		if err := s.telegramManager.SendMessage(p.TelegramAccountID, p.ChatID.Int64, 0, p.ImageURL); err != nil {
			log.Printf("[FollowUp] Failed to push Telegram image to %s: %v", p.CustomerID, err)
		}
	}
	return nil
}
