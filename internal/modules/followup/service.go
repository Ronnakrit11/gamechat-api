package followup

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/realtime"
)

type Service struct {
	repo        *Repository
	lineService *line.Service
	messageRepo *message.Repository
	hub         *realtime.Hub
}

func NewService(repo *Repository, lineService *line.Service, messageRepo *message.Repository, hub *realtime.Hub) *Service {
	return &Service{
		repo:        repo,
		lineService: lineService,
		messageRepo: messageRepo,
		hub:         hub,
	}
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
// for the given LINE account. Skips if no active flow exists or if already enrolled.
func (s *Service) AutoEnroll(conversationID, lineAccountID string) error {
	// Check if already enrolled in any active follow-up
	existing, err := s.repo.GetFollowUp(conversationID)
	if err == nil && existing != nil && existing.IsActive {
		// Already enrolled and active — skip
		return nil
	}

	// Find default active flow for this LINE account
	flow, err := s.repo.GetDefaultFlowForLineAccount(lineAccountID)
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

func (s *Service) SetPaymentStatus(conversationID, lineAccountID, status string) error {
	if status == "paid" {
		return s.repo.SetPaymentStatus(conversationID, "paid")
	}

	// status == "pending" — find or create follow-up
	flow, err := s.repo.GetDefaultFlowForLineAccount(lineAccountID)
	if err != nil {
		return fmt.Errorf("no active flow for this LINE account: %w", err)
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
		// Get LINE account with access token
		account, err := s.lineService.GetByIDWithSecret(p.LineAccountID)
		if err != nil {
			log.Printf("[FollowUp] Failed to get LINE account %s: %v", p.LineAccountID, err)
			continue
		}

		client := line.NewClient(account.AccessToken)

		// Send text message
		if p.MessageText != "" {
			if err := client.PushMessage(p.CustomerID, p.MessageText); err != nil {
				log.Printf("[FollowUp] Failed to push message to %s: %v", p.CustomerID, err)
				continue
			}
		}

		// Send image if present
		if p.ImageURL != "" {
			if err := client.PushImageMessage(p.CustomerID, p.ImageURL); err != nil {
				log.Printf("[FollowUp] Failed to push image to %s: %v", p.CustomerID, err)
			}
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
