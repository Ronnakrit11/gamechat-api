package greeting

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/aiknowledge"
	"github.com/ronnakrit/chat-api/internal/modules/appointment"
	"github.com/ronnakrit/chat-api/internal/modules/booking"
	"github.com/ronnakrit/chat-api/internal/modules/channel/facebook"
	"github.com/ronnakrit/chat-api/internal/modules/channel/instagram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/channel/telegram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/waha"
	"github.com/ronnakrit/chat-api/internal/modules/channel/whatsapp"
	"github.com/ronnakrit/chat-api/internal/modules/clinicbooking"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/modules/spabooking"
	"github.com/ronnakrit/chat-api/internal/modules/telegramnotify"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/sashabaranov/go-openai"
)

type Service struct {
	repo               *Repository
	nodeRepo           *NodeRepository
	lineService        *line.Service
	facebookRepo       *facebook.Repository
	whatsappRepo       *whatsapp.Repository
	wahaRepo           *waha.Repository
	wahaService        *waha.Service
	telegramRepo       *telegram.Repository
	telegramManager    *telegram.TelegramManager
	messageRepo        *message.Repository
	hub                *realtime.Hub
	telegramNotify     *telegramnotify.Service
	aiKnowledgeService *aiknowledge.Service
	openaiApiKey       string
	bookingService     *booking.Service
	appointmentService *appointment.Service
	clinicBooking      *clinicbooking.Service
	instagramRepo      *instagram.Repository
	spaBookingService  *spabooking.Service
}

// MessageSender abstracts channel-specific message sending for greeting flows.
type MessageSender interface {
	ChannelType() string
	ChannelName() string
	SendText(recipientID, text string, quickReplies []string) error
	SendImage(recipientID, imageURL string) error
	SendFlexMessage(recipientID, altText string, contents map[string]interface{}) error
	GetUserName(userID string) string
	TenantID() string
}

// lineSender implements MessageSender for LINE OA.
type lineSender struct {
	client  *line.Client
	account *line.LineAccount
}

func (s *lineSender) ChannelType() string { return "line" }
func (s *lineSender) ChannelName() string { return s.account.Name }
func (s *lineSender) SendText(recipientID, text string, quickReplies []string) error {
	if len(quickReplies) > 0 {
		return s.client.PushMessageWithQuickReply(recipientID, text, quickReplies)
	}
	return s.client.PushMessage(recipientID, text)
}
func (s *lineSender) SendImage(recipientID, imageURL string) error {
	return s.client.PushImageMessage(recipientID, imageURL)
}
func (s *lineSender) SendFlexMessage(recipientID, altText string, contents map[string]interface{}) error {
	return s.client.PushFlexMessage(recipientID, altText, contents)
}
func (s *lineSender) GetUserName(userID string) string {
	profile, err := s.client.GetProfile(userID)
	if err == nil && profile.DisplayName != "" {
		return profile.DisplayName
	}
	return "คุณพี่"
}
func (s *lineSender) TenantID() string { return s.account.TenantID }

// facebookSender implements MessageSender for Facebook Pages.
type facebookSender struct {
	client *facebook.Client
	page   *facebook.FacebookPage
}

func (s *facebookSender) ChannelType() string { return "facebook" }
func (s *facebookSender) ChannelName() string { return s.page.Name }
func (s *facebookSender) SendText(recipientID, text string, quickReplies []string) error {
	if len(quickReplies) > 0 {
		_, err := s.client.SendMessageWithQuickReplies(recipientID, text, quickReplies)
		return err
	}
	_, err := s.client.SendMessage(recipientID, text)
	return err
}
func (s *facebookSender) SendImage(recipientID, imageURL string) error {
	_, err := s.client.SendImageMessage(recipientID, imageURL)
	return err
}
func (s *facebookSender) SendFlexMessage(recipientID, altText string, contents map[string]interface{}) error {
	_, err := s.client.SendMessage(recipientID, altText)
	return err
}
func (s *facebookSender) GetUserName(userID string) string {
	profile, err := s.client.GetUserProfile(userID)
	if err == nil && profile.Name != "" {
		return profile.Name
	}
	return "คุณพี่"
}
func (s *facebookSender) TenantID() string { return s.page.TenantID }

// whatsappSender implements MessageSender for WhatsApp Business accounts.
type whatsappSender struct {
	client  *whatsapp.Client
	account *whatsapp.WhatsAppAccount
}

func (s *whatsappSender) ChannelType() string { return "whatsapp" }
func (s *whatsappSender) ChannelName() string { return s.account.Name }
func (s *whatsappSender) SendText(recipientID, text string, quickReplies []string) error {
	// WhatsApp Business API doesn't support free-form quick-reply buttons outside
	// approved templates, so quick replies are sent as plain text.
	_, err := s.client.SendTextMessage(recipientID, text)
	return err
}
func (s *whatsappSender) SendImage(recipientID, imageURL string) error {
	_, err := s.client.SendImageMessage(recipientID, imageURL, "")
	return err
}
func (s *whatsappSender) SendFlexMessage(recipientID, altText string, contents map[string]interface{}) error {
	_, err := s.client.SendTextMessage(recipientID, altText)
	return err
}
func (s *whatsappSender) GetUserName(userID string) string { return "คุณพี่" }
func (s *whatsappSender) TenantID() string                 { return s.account.TenantID }

// wahaSender implements MessageSender for WAHA (QR-scan) WhatsApp accounts. It reports
// the same ChannelType as whatsappSender since both share the "whatsapp" product channel.
type wahaSender struct {
	service *waha.Service
	account *waha.WAHAAccount
}

func (s *wahaSender) ChannelType() string { return "whatsapp" }
func (s *wahaSender) ChannelName() string { return s.account.Name }
func (s *wahaSender) SendText(recipientID, text string, quickReplies []string) error {
	return s.service.SendMessage(s.account.ID, recipientID, text)
}
func (s *wahaSender) SendImage(recipientID, imageURL string) error {
	return s.service.SendImage(s.account.ID, recipientID, imageURL, "")
}
func (s *wahaSender) SendFlexMessage(recipientID, altText string, contents map[string]interface{}) error {
	return s.service.SendMessage(s.account.ID, recipientID, altText)
}
func (s *wahaSender) GetUserName(userID string) string { return "คุณพี่" }
func (s *wahaSender) TenantID() string                 { return s.account.TenantID }

// telegramSender implements MessageSender for Telegram (MTProto) accounts.
type telegramSender struct {
	manager *telegram.TelegramManager
	account *telegram.TelegramAccount
}

func (s *telegramSender) ChannelType() string { return "telegram" }
func (s *telegramSender) ChannelName() string { return s.account.Name }
func (s *telegramSender) SendText(recipientID, text string, quickReplies []string) error {
	chatID, err := strconv.ParseInt(recipientID, 10, 64)
	if err != nil {
		return err
	}
	return s.manager.SendMessage(s.account.ID, chatID, 0, text)
}
func (s *telegramSender) SendImage(recipientID, imageURL string) error {
	// MTProto photo upload isn't implemented — send the image URL as a text message.
	chatID, err := strconv.ParseInt(recipientID, 10, 64)
	if err != nil {
		return err
	}
	return s.manager.SendMessage(s.account.ID, chatID, 0, imageURL)
}
func (s *telegramSender) SendFlexMessage(recipientID, altText string, contents map[string]interface{}) error {
	return s.SendText(recipientID, altText, nil)
}
func (s *telegramSender) GetUserName(userID string) string { return "คุณพี่" }
func (s *telegramSender) TenantID() string                 { return s.account.TenantID }

func (s *Service) SetBookingService(svc *booking.Service) {
	s.bookingService = svc
}

func (s *Service) SetAppointmentService(svc *appointment.Service) {
	s.appointmentService = svc
}

func (s *Service) SetClinicBookingService(svc *clinicbooking.Service) {
	s.clinicBooking = svc
}

func (s *Service) SetInstagramRepository(repo *instagram.Repository) {
	s.instagramRepo = repo
}

func (s *Service) SetSpaBookingService(svc *spabooking.Service) {
	s.spaBookingService = svc
}

func NewService(repo *Repository, nodeRepo *NodeRepository, lineService *line.Service, messageRepo *message.Repository, hub *realtime.Hub) *Service {
	return &Service{
		repo:        repo,
		nodeRepo:    nodeRepo,
		lineService: lineService,
		messageRepo: messageRepo,
		hub:         hub,
	}
}

func (s *Service) SetTelegramNotifyService(tn *telegramnotify.Service) {
	s.telegramNotify = tn
}

func (s *Service) SetFacebookRepository(repo *facebook.Repository) {
	s.facebookRepo = repo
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

func (s *Service) SetAIKnowledgeService(aiKnowledge *aiknowledge.Service, openaiApiKey string) {
	s.aiKnowledgeService = aiKnowledge
	s.openaiApiKey = openaiApiKey
}

func (s *Service) Create(g *GreetingMessage) (*GreetingMessage, error) {
	g.ID = uuid.New().String()
	if err := s.repo.Create(g); err != nil {
		return nil, err
	}
	return s.repo.Get(g.TenantID, g.ID)
}

func (s *Service) List(tenantID string) ([]*GreetingMessage, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Get(tenantID, id string) (*GreetingMessage, error) {
	return s.repo.Get(tenantID, id)
}

func (s *Service) Update(g *GreetingMessage) (*GreetingMessage, error) {
	if err := s.repo.Update(g); err != nil {
		return nil, err
	}
	return s.repo.Get(g.TenantID, g.ID)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

// Clone duplicates a greeting message and all its flow nodes to a new (or same) channel account.
type CloneTarget struct {
	ChannelType        string
	LineAccountID      string
	FacebookPageID     string
	WhatsappAccountID  string
	WahaAccountID      string
	TelegramAccountID  string
	InstagramAccountID string
}

func (s *Service) Clone(tenantID, sourceID string, target CloneTarget) (*GreetingMessage, error) {
	// Get source greeting
	src, err := s.repo.Get(tenantID, sourceID)
	if err != nil {
		return nil, err
	}

	channelType := target.ChannelType
	if channelType == "" {
		channelType = src.ChannelType
	}

	// Create new greeting
	newG := &GreetingMessage{
		TenantID:           tenantID,
		ChannelType:        channelType,
		LineAccountID:      target.LineAccountID,
		FacebookPageID:     target.FacebookPageID,
		WhatsappAccountID:  target.WhatsappAccountID,
		WahaAccountID:      target.WahaAccountID,
		TelegramAccountID:  target.TelegramAccountID,
		InstagramAccountID: target.InstagramAccountID,
		MessageText:        src.MessageText,
		ImageURL:           src.ImageURL,
		QuickReplies:       src.QuickReplies,
		IsActive:           false, // cloned as inactive
	}
	switch channelType {
	case "line":
		if newG.LineAccountID == "" {
			newG.LineAccountID = src.LineAccountID
		}
		newG.FacebookPageID, newG.WhatsappAccountID, newG.WahaAccountID, newG.TelegramAccountID = "", "", "", ""
	case "facebook":
		if newG.FacebookPageID == "" {
			newG.FacebookPageID = src.FacebookPageID
		}
		newG.LineAccountID, newG.WhatsappAccountID, newG.WahaAccountID, newG.TelegramAccountID = "", "", "", ""
	case "whatsapp":
		if newG.WhatsappAccountID == "" && newG.WahaAccountID == "" {
			newG.WhatsappAccountID = src.WhatsappAccountID
			newG.WahaAccountID = src.WahaAccountID
		}
		newG.LineAccountID, newG.FacebookPageID, newG.TelegramAccountID = "", "", ""
	case "telegram":
		if newG.TelegramAccountID == "" {
			newG.TelegramAccountID = src.TelegramAccountID
		}
		newG.LineAccountID, newG.FacebookPageID, newG.WhatsappAccountID, newG.WahaAccountID, newG.InstagramAccountID = "", "", "", "", ""
	case "instagram":
		if newG.InstagramAccountID == "" {
			newG.InstagramAccountID = src.InstagramAccountID
		}
		newG.LineAccountID, newG.FacebookPageID, newG.WhatsappAccountID, newG.WahaAccountID, newG.TelegramAccountID = "", "", "", "", ""
	}
	if channelType != "instagram" {
		newG.InstagramAccountID = ""
	}
	newG.ID = uuid.New().String()
	if err := s.repo.Create(newG); err != nil {
		return nil, err
	}

	// Clone flow nodes
	srcNodes, err := s.nodeRepo.ListNodes(sourceID)
	if err != nil {
		return nil, err
	}

	// Map old node IDs to new node IDs
	idMap := make(map[string]string)
	for _, n := range srcNodes {
		idMap[n.ID] = uuid.New().String()
	}

	// Create nodes in order (parents first — sorted by depth via sort_order)
	for _, n := range srcNodes {
		var newParent *string
		if n.ParentNodeID != nil {
			mapped := idMap[*n.ParentNodeID]
			newParent = &mapped
		}
		newNode := &FlowNode{
			ID:           idMap[n.ID],
			GreetingID:   newG.ID,
			ParentNodeID: newParent,
			TriggerText:  n.TriggerText,
			NodeType:     n.NodeType,
			MessageText:  n.MessageText,
			ImageURL:     n.ImageURL,
			QuickReplies: n.QuickReplies,
			ImagemapData: n.ImagemapData,
			SortOrder:    n.SortOrder,
		}
		if err := s.nodeRepo.CreateNode(newNode); err != nil {
			log.Printf("[Greeting] Failed to clone node %s: %v", n.ID, err)
		}
	}

	return s.repo.Get(tenantID, newG.ID)
}

// SendGreeting sends the greeting message to a new customer via LINE push message.
// Called when a new conversation is created (first message from customer).
func (s *Service) SendGreeting(lineAccountID, customerID, conversationID string) error {
	account, err := s.lineService.GetByIDWithSecret(lineAccountID)
	if err != nil {
		log.Printf("[Greeting] Failed to get LINE account %s: %v", lineAccountID, err)
		return err
	}
	sender := &lineSender{client: line.NewClient(account.AccessToken), account: account}
	return s.sendGreetingInternal(sender, lineAccountID, customerID, conversationID)
}

// SendGreetingForFacebook sends the greeting message to a new customer via Facebook Messenger.
func (s *Service) SendGreetingForFacebook(pageID, senderID, conversationID string) error {
	if s.facebookRepo == nil {
		return nil
	}
	page, err := s.facebookRepo.GetByIDWithToken(pageID)
	if err != nil {
		log.Printf("[Greeting] Failed to get Facebook page %s: %v", pageID, err)
		return err
	}
	sender := &facebookSender{client: facebook.NewClient(page.PageAccessToken, page.PageID), page: page}
	return s.sendGreetingInternal(sender, pageID, senderID, conversationID)
}

// SendGreetingForInstagram sends the greeting message to a new customer via Instagram DM.
func (s *Service) SendGreetingForInstagram(accountID, senderID, conversationID string) error {
	sender := s.instagramSender(accountID)
	if sender == nil {
		return nil
	}
	return s.sendGreetingInternal(sender, accountID, senderID, conversationID)
}

// HandleFlowReplyForInstagram checks if an incoming Instagram message matches a flow node trigger.
func (s *Service) HandleFlowReplyForInstagram(accountID, senderID, conversationID, messageText string) bool {
	sender := s.instagramSender(accountID)
	if sender == nil {
		return false
	}
	return s.handleFlowReplyInternal(sender, senderID, conversationID, messageText)
}

// SendGreetingForWhatsapp sends the greeting message to a new customer via WhatsApp.
func (s *Service) SendGreetingForWhatsapp(accountID, customerID, conversationID string) error {
	if s.whatsappRepo == nil {
		return nil
	}
	account, err := s.whatsappRepo.GetByIDWithSecret(accountID)
	if err != nil {
		log.Printf("[Greeting] Failed to get WhatsApp account %s: %v", accountID, err)
		return err
	}
	sender := &whatsappSender{client: whatsapp.NewClient(account.AccessToken, account.PhoneNumberID), account: account}
	return s.sendGreetingInternal(sender, accountID, customerID, conversationID)
}

// SendGreetingForWaha sends the greeting message to a new customer via a WAHA (QR-scan) WhatsApp account.
func (s *Service) SendGreetingForWaha(accountID, customerID, conversationID string) error {
	if s.wahaRepo == nil || s.wahaService == nil {
		return nil
	}
	account, err := s.wahaRepo.GetByID(accountID)
	if err != nil {
		log.Printf("[Greeting] Failed to get WAHA account %s: %v", accountID, err)
		return err
	}
	sender := &wahaSender{service: s.wahaService, account: account}
	return s.sendGreetingInternal(sender, accountID, customerID, conversationID)
}

// SendGreetingForTelegram sends the greeting message to a new customer via Telegram.
func (s *Service) SendGreetingForTelegram(accountID, customerID, conversationID string) error {
	if s.telegramRepo == nil || s.telegramManager == nil {
		return nil
	}
	account, err := s.telegramRepo.GetByID(accountID)
	if err != nil {
		log.Printf("[Greeting] Failed to get Telegram account %s: %v", accountID, err)
		return err
	}
	sender := &telegramSender{manager: s.telegramManager, account: account}
	return s.sendGreetingInternal(sender, accountID, customerID, conversationID)
}

// sendGreetingInternal is the channel-agnostic greeting sender.
// accountID is the LINE account ID or Facebook page ID (used for greeting lookup).
func (s *Service) sendGreetingInternal(sender MessageSender, accountID, customerID, conversationID string) error {
	g, err := s.repo.GetActiveForChannel(sender.ChannelType(), accountID)
	if err != nil {
		// No active greeting — not an error, just skip
		return nil
	}

	// Check cooldown logic:
	// cooldown_minutes = 0 → only send for brand new conversations (no previous messages except the current one)
	// cooldown_minutes > 0 → send if last message (before current) is older than cooldown; reset session if expired
	var lastMsgTime *time.Time
	err2 := s.messageRepo.DB().DB.QueryRow(
		`SELECT MAX(created_at) FROM messages WHERE conversation_id = $1 AND created_at < NOW() - INTERVAL '2 seconds'`,
		conversationID,
	).Scan(&lastMsgTime)

	existingSession, _ := s.nodeRepo.GetSession(conversationID)

	if g.CooldownMinutes == 0 {
		// Only new conversations: if there are previous messages, skip
		if err2 == nil && lastMsgTime != nil {
			log.Printf("[Greeting] Skipping greeting for conversation %s: has previous messages (cooldown=0, new only)", conversationID)
			return nil
		}
	} else {
		// Cooldown mode
		if err2 == nil && lastMsgTime != nil {
			elapsed := time.Since(*lastMsgTime)
			cooldown := time.Duration(g.CooldownMinutes) * time.Minute
			if elapsed < cooldown {
				// Within cooldown — skip greeting (flow session may still be active)
				log.Printf("[Greeting] Cooldown active for conversation %s: last msg %v ago, cooldown %v", conversationID, elapsed, cooldown)
				return nil
			}
			// Cooldown expired — delete old session so we can start fresh
			if existingSession != nil {
				log.Printf("[Greeting] Cooldown expired for conversation %s: deleting old flow session", conversationID)
				s.nodeRepo.DeleteSession(conversationID)
				existingSession = nil
			}
		}
	}

	// If there's still an active flow session (not expired), don't resend greeting
	if existingSession != nil {
		log.Printf("[Greeting] Skipping greeting for conversation %s: active flow session exists", conversationID)
		return nil
	}

	// Fetch customer profile for name placeholder
	customerName := sender.GetUserName(customerID)

	tenantID := sender.TenantID()

	if g.MessageText != "" {
		// Replace {{name}} placeholder with actual customer name
		msgText := strings.ReplaceAll(g.MessageText, "{{name}}", customerName)

		// Send with or without quick replies
		if err := sender.SendText(customerID, msgText, []string(g.QuickReplies)); err != nil {
			log.Printf("[Greeting] Failed to send text to %s: %v", customerID, err)
			return err
		}

		// Save message to DB
		now := time.Now()
		msg := &message.Message{
			ID:             uuid.New().String(),
			ConversationID: conversationID,
			Content:        msgText,
			Sender:         "agent",
			Status:         "sent",
			Timestamp:      now,
		}
		if err := s.messageRepo.Create(msg); err != nil {
			log.Printf("[Greeting] Failed to save message to DB: %v", err)
		}

		// Broadcast via WebSocket
		s.hub.BroadcastToTenant(tenantID, realtime.Message{
			Type: "new_message",
			Payload: map[string]interface{}{
				"conversationId": conversationID,
				"message":        msg,
			},
		})
	}

	if g.ImageURL != "" && g.ImageURL != "-" {
		if err := sender.SendImage(customerID, g.ImageURL); err != nil {
			log.Printf("[Greeting] Failed to send image to %s: %v", customerID, err)
		} else {
			// Save image message to DB
			now := time.Now()
			imgMsg := &message.Message{
				ID:             uuid.New().String(),
				ConversationID: conversationID,
				Content:        "[Image]",
				ImageURL:       g.ImageURL,
				Sender:         "agent",
				Status:         "sent",
				Timestamp:      now,
			}
			if err := s.messageRepo.Create(imgMsg); err != nil {
				log.Printf("[Greeting] Failed to save image message to DB: %v", err)
			}

			s.hub.BroadcastToTenant(tenantID, realtime.Message{
				Type: "new_message",
				Payload: map[string]interface{}{
					"conversationId": conversationID,
					"message":        imgMsg,
				},
			})
		}
	}

	// Create flow session so we can track which node the customer is at
	// But first check if a booking flow session was created concurrently — don't overwrite it
	latestSession, _ := s.nodeRepo.GetSession(conversationID)
	if latestSession != nil && latestSession.BookingContext != nil && latestSession.BookingContext.Step != "" {
		log.Printf("[Greeting] Skipping session create — booking flow already active for conversation %s", conversationID)
	} else if latestSession != nil && latestSession.CurrentNodeID != nil {
		log.Printf("[Greeting] Skipping session create — flow session with active node exists for conversation %s", conversationID)
	} else {
		session := &FlowSession{
			ID:             uuid.New().String(),
			ConversationID: conversationID,
			CurrentNodeID:  nil, // root level
			GreetingID:     g.ID,
		}
		if err := s.nodeRepo.UpsertSession(session); err != nil {
			log.Printf("[Greeting] Failed to create flow session: %v", err)
		}
	}

	log.Printf("[Greeting] Sent greeting to customer %s (%s) on %s account %s", customerID, customerName, sender.ChannelType(), accountID)
	return nil
}

// --- Flow Node CRUD ---

func (s *Service) CreateNode(n *FlowNode) (*FlowNode, error) {
	n.ID = uuid.New().String()
	if err := s.nodeRepo.CreateNode(n); err != nil {
		return nil, err
	}
	return s.nodeRepo.GetNode(n.ID)
}

func (s *Service) ListNodes(greetingID string) ([]*FlowNode, error) {
	return s.nodeRepo.ListNodes(greetingID)
}

func (s *Service) UpdateNode(n *FlowNode) (*FlowNode, error) {
	if err := s.nodeRepo.UpdateNode(n); err != nil {
		return nil, err
	}
	return s.nodeRepo.GetNode(n.ID)
}

func (s *Service) DeleteNode(id string) error {
	return s.nodeRepo.DeleteNode(id)
}

// HandleFlowReply checks if an incoming message matches a flow node trigger.
// Returns true if handled (sent next node), false if not in a flow or no match.
func (s *Service) HandleFlowReply(lineAccountID, customerID, conversationID, messageText string) bool {
	account, err := s.lineService.GetByIDWithSecret(lineAccountID)
	if err != nil {
		log.Printf("[GreetingFlow] Failed to get LINE account %s: %v", lineAccountID, err)
		return false
	}
	sender := &lineSender{client: line.NewClient(account.AccessToken), account: account}
	return s.handleFlowReplyInternal(sender, customerID, conversationID, messageText)
}

// HandleFlowReplyForFacebook checks if an incoming Facebook message matches a flow node trigger.
func (s *Service) HandleFlowReplyForFacebook(pageID, senderID, conversationID, messageText string) bool {
	if s.facebookRepo == nil {
		return false
	}
	page, err := s.facebookRepo.GetByIDWithToken(pageID)
	if err != nil {
		log.Printf("[GreetingFlow] Failed to get Facebook page %s: %v", pageID, err)
		return false
	}
	sender := &facebookSender{client: facebook.NewClient(page.PageAccessToken, page.PageID), page: page}
	return s.handleFlowReplyInternal(sender, senderID, conversationID, messageText)
}

// HandleFlowReplyForWhatsapp checks if an incoming WhatsApp message matches a flow node trigger.
func (s *Service) HandleFlowReplyForWhatsapp(accountID, customerID, conversationID, messageText string) bool {
	if s.whatsappRepo == nil {
		return false
	}
	account, err := s.whatsappRepo.GetByIDWithSecret(accountID)
	if err != nil {
		log.Printf("[GreetingFlow] Failed to get WhatsApp account %s: %v", accountID, err)
		return false
	}
	sender := &whatsappSender{client: whatsapp.NewClient(account.AccessToken, account.PhoneNumberID), account: account}
	return s.handleFlowReplyInternal(sender, customerID, conversationID, messageText)
}

// HandleFlowReplyForWaha checks if an incoming WAHA (QR-scan) WhatsApp message matches a flow node trigger.
func (s *Service) HandleFlowReplyForWaha(accountID, customerID, conversationID, messageText string) bool {
	if s.wahaRepo == nil || s.wahaService == nil {
		return false
	}
	account, err := s.wahaRepo.GetByID(accountID)
	if err != nil {
		log.Printf("[GreetingFlow] Failed to get WAHA account %s: %v", accountID, err)
		return false
	}
	sender := &wahaSender{service: s.wahaService, account: account}
	return s.handleFlowReplyInternal(sender, customerID, conversationID, messageText)
}

// HandleFlowReplyForTelegram checks if an incoming Telegram message matches a flow node trigger.
func (s *Service) HandleFlowReplyForTelegram(accountID, customerID, conversationID, messageText string) bool {
	if s.telegramRepo == nil || s.telegramManager == nil {
		return false
	}
	account, err := s.telegramRepo.GetByID(accountID)
	if err != nil {
		log.Printf("[GreetingFlow] Failed to get Telegram account %s: %v", accountID, err)
		return false
	}
	sender := &telegramSender{manager: s.telegramManager, account: account}
	return s.handleFlowReplyInternal(sender, customerID, conversationID, messageText)
}

// handleFlowReplyInternal is the channel-agnostic flow reply handler.
func (s *Service) handleFlowReplyInternal(sender MessageSender, customerID, conversationID, messageText string) bool {
	accountID := sender.ChannelType() + ":" + sender.TenantID() // for logging only
	session, err := s.nodeRepo.GetSession(conversationID)
	if err != nil {
		// No session — but check if there's an active greeting with root children matching this trigger
		g, gErr := s.repo.GetActiveForChannel(sender.ChannelType(), channelAccountID(sender))
		if gErr != nil {
			return false
		}
		rootChildren, rcErr := s.nodeRepo.GetRootChildren(g.ID)
		if rcErr != nil || len(rootChildren) == 0 {
			return false
		}
		var matched *FlowNode
		for _, child := range rootChildren {
			if strings.EqualFold(strings.TrimSpace(child.TriggerText), strings.TrimSpace(messageText)) {
				matched = child
				break
			}
		}
		if matched == nil {
			return false
		}
		// Re-create session and process the matched node
		log.Printf("[GreetingFlow] No session but trigger '%s' matched root child %s — re-creating session", messageText, matched.ID)
		session = &FlowSession{
			ID:             uuid.New().String(),
			ConversationID: conversationID,
			GreetingID:     g.ID,
		}
		s.nodeRepo.UpsertSession(session)

		if matched.NodeType == "book_appointment" {
			session.CurrentNodeID = &matched.ID
			s.nodeRepo.UpsertSession(session)
			go s.handleBookingNode(sender, customerID, conversationID, messageText, matched, session)
			return true
		}

		targetNode := matched
		if matched.GoToNodeID != nil && *matched.GoToNodeID != "" {
			if jumpNode, jErr := s.nodeRepo.GetNode(*matched.GoToNodeID); jErr == nil {
				targetNode = jumpNode
			}
		}
		go func() {
			if err := s.sendNodeMessage(sender, customerID, conversationID, targetNode); err != nil {
				log.Printf("[GreetingFlow] Failed to send node %s: %v", targetNode.ID, err)
			}
			session.CurrentNodeID = &targetNode.ID
			s.nodeRepo.UpsertSession(session)
		}()
		return true
	}

	log.Printf("[GreetingFlow] Session found for conversation %s: greetingID=%s, currentNodeID=%v, hasBookingCtx=%v", conversationID, session.GreetingID, session.CurrentNodeID, session.BookingContext != nil)
	if session.BookingContext != nil {
		log.Printf("[GreetingFlow] BookingContext: step=%s, nodeID=%s, date=%s", session.BookingContext.Step, session.BookingContext.NodeID, session.BookingContext.Date)
	}

	// If already in a booking flow — continue it
	if session.BookingContext != nil && session.BookingContext.Step != "" && session.CurrentNodeID != nil {
		currentNode, nodeErr := s.nodeRepo.GetNode(*session.CurrentNodeID)
		if nodeErr == nil && currentNode.NodeType == "book_appointment" {
			log.Printf("[GreetingFlow] Continuing booking flow for conversation %s at step %s", conversationID, session.BookingContext.Step)
			go s.handleBookingNode(sender, customerID, conversationID, messageText, currentNode, session)
			return true
		}
		if nodeErr != nil {
			log.Printf("[GreetingFlow] Failed to get current node %s: %v", *session.CurrentNodeID, nodeErr)
		} else {
			log.Printf("[GreetingFlow] Current node %s type=%s (not book_appointment)", currentNode.ID, currentNode.NodeType)
		}
	}

	// Get candidate child nodes
	var children []*FlowNode
	if session.CurrentNodeID == nil {
		// At root level — match against root children
		children, err = s.nodeRepo.GetRootChildren(session.GreetingID)
	} else {
		children, err = s.nodeRepo.GetChildNodes(*session.CurrentNodeID)
	}
	if err != nil || len(children) == 0 {
		// No children — check useAiReply, captureResponse, then goToNodeId
		if session.CurrentNodeID != nil {
			currentNode, nodeErr := s.nodeRepo.GetNode(*session.CurrentNodeID)
			if nodeErr == nil {
				// Check useAiReply — use AI knowledge to reply
				if currentNode.UseAiReply {
					log.Printf("[GreetingFlow] No children, UseAiReply enabled on node %s — generating AI reply for '%s'", currentNode.ID, messageText)
					go s.handleAiReply(sender, customerID, conversationID, messageText, currentNode, session)
					return true
				}
				// Check captureResponse — capture free-text input and notify Telegram
				if currentNode.CaptureResponse {
					log.Printf("[GreetingFlow] No children, CaptureResponse enabled on node %s — capturing '%s'", currentNode.ID, messageText)
					// Delete session BEFORE goroutine so next message starts fresh flow
					s.nodeRepo.DeleteSession(conversationID)
					go s.handleCapturedResponse(sender, customerID, conversationID, currentNode, messageText)
					return true
				}
				// Check goToNodeId to jump back
				if currentNode.GoToNodeID != nil && *currentNode.GoToNodeID != "" {
					jumpNode, jumpErr := s.nodeRepo.GetNode(*currentNode.GoToNodeID)
					if jumpErr == nil {
						log.Printf("[GreetingFlow] No children but current node has goToNodeId — jumping to %s", jumpNode.ID)
						go func() {
							if err := s.sendNodeMessage(sender, customerID, conversationID, jumpNode); err != nil {
								log.Printf("[GreetingFlow] Failed to send jump node %s: %v", jumpNode.ID, err)
							}
							session.CurrentNodeID = &jumpNode.ID
							if err := s.nodeRepo.UpsertSession(session); err != nil {
								log.Printf("[GreetingFlow] Failed to update session: %v", err)
							}
						}()
						return true
					}
				}
			}
		}
		log.Printf("[GreetingFlow] No children found (err=%v, count=%d) — deleting stale session", err, len(children))
		s.nodeRepo.DeleteSession(conversationID)
		return false
	}

	log.Printf("[GreetingFlow] Found %d children, looking for trigger '%s'", len(children), messageText)
	for _, child := range children {
		log.Printf("[GreetingFlow]   child id=%s trigger='%s'", child.ID, child.TriggerText)
	}

	// Find matching child by trigger_text
	var matched *FlowNode
	for _, child := range children {
		if strings.EqualFold(strings.TrimSpace(child.TriggerText), strings.TrimSpace(messageText)) {
			matched = child
			break
		}
	}
	if matched == nil {
		log.Printf("[GreetingFlow] No trigger match for '%s'", messageText)
		if session.CurrentNodeID != nil {
			currentNode, nodeErr := s.nodeRepo.GetNode(*session.CurrentNodeID)
			if nodeErr == nil {
				// Check useAiReply — use AI knowledge to reply
				if currentNode.UseAiReply {
					log.Printf("[GreetingFlow] UseAiReply enabled on node %s — generating AI reply for '%s'", currentNode.ID, messageText)
					go s.handleAiReply(sender, customerID, conversationID, messageText, currentNode, session)
					return true
				}
				// Check captureResponse — capture free-text input
				if currentNode.CaptureResponse {
					log.Printf("[GreetingFlow] CaptureResponse enabled on node %s — capturing '%s'", currentNode.ID, messageText)
					s.nodeRepo.DeleteSession(conversationID)
					go s.handleCapturedResponse(sender, customerID, conversationID, currentNode, messageText)
					return true
				}
			}
		}

		// Fallback: try matching against root children (e.g. persistent menu triggers)
		if session.CurrentNodeID != nil {
			rootChildren, rcErr := s.nodeRepo.GetRootChildren(session.GreetingID)
			if rcErr == nil && len(rootChildren) > 0 {
				for _, child := range rootChildren {
					if strings.EqualFold(strings.TrimSpace(child.TriggerText), strings.TrimSpace(messageText)) {
						matched = child
						break
					}
				}
			}
			if matched != nil {
				log.Printf("[GreetingFlow] Root fallback matched node %s for trigger '%s' — resetting session to root", matched.ID, messageText)
				// Reset session to root level
				session.CurrentNodeID = nil
				s.nodeRepo.UpsertSession(session)

				if matched.NodeType == "book_appointment" {
					session.CurrentNodeID = &matched.ID
					s.nodeRepo.UpsertSession(session)
					go s.handleBookingNode(sender, customerID, conversationID, messageText, matched, session)
					return true
				}

				targetNode := matched
				if matched.GoToNodeID != nil && *matched.GoToNodeID != "" {
					if jumpNode, jErr := s.nodeRepo.GetNode(*matched.GoToNodeID); jErr == nil {
						targetNode = jumpNode
					}
				}
				go func() {
					if err := s.sendNodeMessage(sender, customerID, conversationID, targetNode); err != nil {
						log.Printf("[GreetingFlow] Failed to send root fallback node %s: %v", targetNode.ID, err)
					}
					session.CurrentNodeID = &targetNode.ID
					s.nodeRepo.UpsertSession(session)
				}()
				return true
			}
		}

		return false
	}

	log.Printf("[GreetingFlow] Matched node %s (type=%s) for trigger '%s'", matched.ID, matched.NodeType, messageText)

	// If matched node is a booking node — start booking flow
	if matched.NodeType == "book_appointment" {
		session.CurrentNodeID = &matched.ID
		s.nodeRepo.UpsertSession(session)
		go s.handleBookingNode(sender, customerID, conversationID, messageText, matched, session)
		return true
	}

	// If matched node has useAiReply — show its own message and stay on this node
	if matched.UseAiReply {
		log.Printf("[GreetingFlow] Node %s has useAiReply — showing node message and staying here", matched.ID)
		go func() {
			if err := s.sendNodeMessage(sender, customerID, conversationID, matched); err != nil {
				log.Printf("[GreetingFlow] Failed to send node %s: %v", matched.ID, err)
			}
			session.CurrentNodeID = &matched.ID
			if err := s.nodeRepo.UpsertSession(session); err != nil {
				log.Printf("[GreetingFlow] Failed to update session: %v", err)
			}
		}()
		return true
	}

	// Check if this node has a GoToNodeID — if so, jump to that node instead
	targetNode := matched
	if matched.GoToNodeID != nil && *matched.GoToNodeID != "" {
		jumpNode, err := s.nodeRepo.GetNode(*matched.GoToNodeID)
		if err != nil {
			log.Printf("[GreetingFlow] GoToNodeID %s not found: %v — falling back to matched node", *matched.GoToNodeID, err)
		} else {
			log.Printf("[GreetingFlow] Jumping to node %s (type=%s) via goToNodeId", jumpNode.ID, jumpNode.NodeType)
			targetNode = jumpNode
		}
	}

	// Send the target node's message
	go func() {
		if err := s.sendNodeMessage(sender, customerID, conversationID, targetNode); err != nil {
			log.Printf("[GreetingFlow] Failed to send node %s: %v", targetNode.ID, err)
		}
		// Update session to point to the target node
		session.CurrentNodeID = &targetNode.ID
		if err := s.nodeRepo.UpsertSession(session); err != nil {
			log.Printf("[GreetingFlow] Failed to update session: %v", err)
		}
	}()

	log.Printf("[GreetingFlow] Flow reply handled on %s account %s", sender.ChannelType(), accountID)
	return true
}

// channelAccountID extracts the LINE account ID or Facebook page ID from the sender.
func channelAccountID(sender MessageSender) string {
	switch s := sender.(type) {
	case *lineSender:
		return s.account.ID
	case *facebookSender:
		return s.page.ID
	case *whatsappSender:
		return s.account.ID
	case *wahaSender:
		return s.account.ID
	case *telegramSender:
		return s.account.ID
	case *igSender:
		return s.account.ID
	}
	return ""
}

// handleAiReply generates an AI reply using ai-knowledge files and sends it via the channel's MessageSender
func (s *Service) handleAiReply(sender MessageSender, customerID, conversationID, customerMessage string, currentNode *FlowNode, session *FlowSession) {
	if s.aiKnowledgeService == nil || s.openaiApiKey == "" {
		log.Printf("[GreetingFlow] AI knowledge service or OpenAI API key not configured — skipping AI reply")
		return
	}

	// Get tenant ID from conversation
	var tenantID string
	err := s.nodeRepo.db.DB.QueryRow(`SELECT tenant_id FROM conversations WHERE id = $1`, conversationID).Scan(&tenantID)
	if err != nil {
		log.Printf("[GreetingFlow] Failed to get tenant ID for conversation %s: %v", conversationID, err)
		return
	}

	log.Printf("[GreetingFlow] AI Reply — tenantID=%s, conversationID=%s, customerMessage='%s'", tenantID, conversationID, customerMessage)

	// Get active AI knowledge files
	aiFiles, err := s.aiKnowledgeService.ListActive(tenantID)
	if err != nil {
		log.Printf("[GreetingFlow] Failed to get AI knowledge files: %v", err)
		return
	}

	log.Printf("[GreetingFlow] Found %d active AI knowledge files for tenant %s", len(aiFiles), tenantID)
	for i, f := range aiFiles {
		log.Printf("[GreetingFlow]   file[%d]: %s (contentLen=%d, active=%v)", i, f.FileName, len(f.Content), f.IsActive)
	}

	if len(aiFiles) == 0 {
		log.Printf("[GreetingFlow] No active AI knowledge files for tenant %s — skipping AI reply", tenantID)
		return
	}

	// Build knowledge context from files
	var fileContext strings.Builder
	for _, f := range aiFiles {
		if f.Content != "" {
			fileContext.WriteString(fmt.Sprintf("--- ไฟล์: %s ---\n", f.FileName))
			content := f.Content
			contentRunes := []rune(content)
			if len(contentRunes) > 15000 {
				content = string(contentRunes[:15000]) + "\n...(ตัดเนื้อหาส่วนที่เหลือ)"
			}
			fileContext.WriteString(content)
			fileContext.WriteString("\n\n")
		}
	}

	if fileContext.Len() == 0 {
		log.Printf("[GreetingFlow] AI knowledge files have no content — skipping AI reply")
		return
	}

	// Build system prompt
	systemPrompt := "คุณเป็นผู้ช่วยตอบคำถามลูกค้าอัตโนมัติ ตอบสุภาพ กระชับ เป็นมิตร\n\n"
	systemPrompt += "ข้อมูล Q&A จากไฟล์ความรู้:\n"
	systemPrompt += fileContext.String()
	systemPrompt += "\nกฎสำคัญ (ต้องทำตามทุกข้อ):\n"
	systemPrompt += "1. ข้อมูลข้างบนเป็นรูปแบบ Q&A (คำถาม-คำตอบ) — เมื่อลูกค้าถามคำถาม ให้หาคำถาม (Q) ที่ตรงกับสิ่งที่ลูกค้าถามมากที่สุด แล้วตอบด้วยคำตอบ (A) ที่คู่กันเท่านั้น\n"
	systemPrompt += "2. ห้ามนำคำตอบจากคำถามอื่นมาปนกัน — ต้องตอบจาก A ที่คู่กับ Q ที่ตรงกับคำถามลูกค้าเท่านั้น\n"
	systemPrompt += "3. ห้ามแต่งเติมข้อมูลเอง ห้ามสรุปรวมจากหลาย Q&A\n"
	systemPrompt += "4. ถ้าไม่มี Q ที่ตรงกับคำถามลูกค้าเลย ให้ตอบว่า \"ขอส่งต่อให้แอดมินตอบนะคะ รอสักครู่ค่ะ\"\n"
	systemPrompt += "5. ตอบเป็นภาษาไทย ยกเว้นลูกค้าถามเป็นภาษาอื่น\n"
	systemPrompt += "6. ห้ามใช้ markdown หรือ formatting พิเศษ ตอบเป็นข้อความธรรมดา\n"

	log.Printf("[GreetingFlow] System prompt length: %d chars, fileContext length: %d chars", len(systemPrompt), fileContext.Len())
	// Log first 500 chars of file context for debugging
	contextPreview := fileContext.String()
	if len(contextPreview) > 500 {
		contextPreview = contextPreview[:500] + "..."
	}
	log.Printf("[GreetingFlow] File context preview: %s", contextPreview)

	// Call OpenAI
	client := openai.NewClient(s.openaiApiKey)
	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: openai.GPT4oMini,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
				{Role: openai.ChatMessageRoleUser, Content: customerMessage},
			},
			MaxTokens:   500,
			Temperature: 0.1,
		},
	)
	if err != nil {
		log.Printf("[GreetingFlow] OpenAI error: %v", err)
		return
	}

	if len(resp.Choices) == 0 {
		log.Printf("[GreetingFlow] OpenAI returned no choices")
		return
	}

	reply := strings.TrimSpace(resp.Choices[0].Message.Content)
	if reply == "" {
		return
	}

	log.Printf("[GreetingFlow] AI reply: %s", reply)

	// Send reply via channel sender
	if err := sender.SendText(customerID, reply, nil); err != nil {
		log.Printf("[GreetingFlow] Failed to send AI reply: %v", err)
		return
	}

	// Save message to DB
	now := time.Now()
	msg := &message.Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        reply,
		Sender:         "agent",
		Status:         "sent",
		Timestamp:      now,
	}
	if err := s.messageRepo.Create(msg); err != nil {
		log.Printf("[GreetingFlow] Failed to save AI reply to DB: %v", err)
	}

	// Broadcast via WebSocket
	s.hub.BroadcastToTenant(sender.TenantID(), realtime.Message{
		Type: "new_message",
		Payload: map[string]interface{}{
			"conversationId": conversationID,
			"message":        msg,
		},
	})

	// After AI reply, update session: if current node has goToNodeId, jump there
	if currentNode.GoToNodeID != nil && *currentNode.GoToNodeID != "" {
		jumpNode, jumpErr := s.nodeRepo.GetNode(*currentNode.GoToNodeID)
		if jumpErr == nil {
			log.Printf("[GreetingFlow] AI reply done — jumping session to goToNodeId %s", jumpNode.ID)
			session.CurrentNodeID = &jumpNode.ID
			if err := s.nodeRepo.UpsertSession(session); err != nil {
				log.Printf("[GreetingFlow] Failed to update session after AI reply: %v", err)
			}
			// Send the target node's message so user sees the menu again
			if sendErr := s.sendNodeMessage(sender, customerID, conversationID, jumpNode); sendErr != nil {
				log.Printf("[GreetingFlow] Failed to send jump node message after AI reply: %v", sendErr)
			}
		} else {
			log.Printf("[GreetingFlow] GoToNodeID %s not found after AI reply: %v", *currentNode.GoToNodeID, jumpErr)
		}
	}
}

// handleCapturedResponse captures user free-text response and sends Telegram notification
func (s *Service) handleCapturedResponse(sender MessageSender, customerID, conversationID string, currentNode *FlowNode, messageText string) {
	// Get customer name + channel name from conversation
	customerName := customerID
	var tenantID string
	var channelName string
	row := s.nodeRepo.db.DB.QueryRow(`
		SELECT c.customer_name, c.tenant_id, COALESCE(la.name, fp.name, '')
		FROM conversations c
		LEFT JOIN line_accounts la ON la.id = c.line_account_id
		LEFT JOIN facebook_pages fp ON fp.id = c.facebook_page_id
		WHERE c.id = $1`, conversationID)
	if err := row.Scan(&customerName, &tenantID, &channelName); err != nil {
		log.Printf("[GreetingFlow] Failed to get customer info: %v", err)
	}

	// Get greeting message name for the title
	greetingName := ""
	if currentNode.GreetingID != "" {
		var gName string
		gRow := s.nodeRepo.db.DB.QueryRow(`SELECT COALESCE(name, '') FROM greeting_messages WHERE id = $1`, currentNode.GreetingID)
		if gRow.Scan(&gName) == nil {
			greetingName = gName
		}
	}

	// Parse user message lines: line1=ชื่อบัญชี, line2=เลขบัญชี, line3=ธนาคาร
	lines := strings.Split(strings.TrimSpace(messageText), "\n")
	accountName := ""
	accountNumber := ""
	bankName := ""
	if len(lines) >= 1 {
		accountName = strings.TrimSpace(lines[0])
	}
	if len(lines) >= 2 {
		accountNumber = strings.TrimSpace(lines[1])
	}
	if len(lines) >= 3 {
		bankName = strings.TrimSpace(lines[2])
	}

	// Determine registration method from node trigger
	method := currentNode.TriggerText
	if method == "" {
		method = "N/A"
	}

	// Build Telegram message in the requested format
	titleName := greetingName
	if titleName == "" {
		titleName = channelName
	}

	// Build detail section based on registration method
	methodLower := strings.ToLower(method)
	var detailSection string
	if strings.Contains(methodLower, "วอลเลท") || strings.Contains(methodLower, "wallet") || strings.Contains(methodLower, "ทรู") {
		// TrueWallet format: line1=ชื่อบัญชี, line2=เบอร์วอเลท
		walletPhone := accountNumber // line2
		detailSection = fmt.Sprintf(
			"วิธีสมัคร: %s\n"+
				"ชื่อบัญชี: %s\n"+
				"เบอร์วอเลท: %s",
			method, accountName, walletPhone)
	} else {
		// Bank format: line1=ชื่อบัญชี, line2=เลขบัญชี, line3=ธนาคาร
		detailSection = fmt.Sprintf(
			"วิธีสมัคร: %s\n"+
				"ชื่อบัญชี: %s\n"+
				"ธนาคาร: %s\n"+
				"เลขบัญชี/Wallet: %s",
			method, accountName, bankName, accountNumber)
	}

	// Send Telegram notification (does not require IsEnabled — that's for OTP only)
	if s.telegramNotify != nil && tenantID != "" {
		settings, err := s.telegramNotify.GetSettings(tenantID)
		log.Printf("[GreetingFlow] Telegram settings for tenant %s: err=%v, settings=%+v", tenantID, err, settings)
		if err == nil && settings != nil && settings.BotToken != "" && settings.ChatID != "" {
			telegramMsg := fmt.Sprintf(
				"🆕 สมัครสมาชิกใหม่ (%s)\n\n"+
					"Line: %s\n"+
					"Username: N/A\n\n"+
					"%s\n\n"+
					"⏳ รอดำเนินการสมัคร",
				titleName, customerName, detailSection)
			log.Printf("[GreetingFlow] Sending Telegram notification: %s", telegramMsg)
			s.sendTelegramNotification(settings.BotToken, settings.ChatID, telegramMsg)
		} else {
			log.Printf("[GreetingFlow] Telegram settings not configured or missing bot_token/chat_id for tenant %s", tenantID)
		}
	} else {
		log.Printf("[GreetingFlow] telegramNotify service is nil or tenantID empty: notify=%v, tenantID=%s", s.telegramNotify != nil, tenantID)
	}

	log.Printf("[GreetingFlow] Captured response on node %s, session already deleted", currentNode.ID)
}

// handleBookingNode handles multi-step booking flow for node_type="book_appointment"
func (s *Service) handleBookingNode(sender MessageSender, customerID, conversationID, messageText string, node *FlowNode, session *FlowSession) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[BookingNode] PANIC recovered: %v", r)
		}
	}()
	log.Printf("[BookingNode] handleBookingNode called: conversation=%s, msg='%s', nodeID=%s, bookingType=%s", conversationID, messageText, node.ID, node.BookingType)
	if s.bookingService == nil {
		log.Printf("[BookingNode] booking service not configured")
		return
	}

	tenantID := sender.TenantID()
	loc, _ := time.LoadLocation("Asia/Bangkok")

	// Clinic bookings pick a service/bundle, a free slot and pay a deposit (see clinic_flow.go).
	if node.BookingType != "spa_booking" && s.clinicBooking != nil {
		s.handleClinicBookingNode(sender, customerID, conversationID, messageText, node, session)
		return
	}

	// Initialize or load booking context
	bc := &BookingContext{BookingType: node.BookingType, NodeID: node.ID}
	if session.BookingContext != nil && session.BookingContext.NodeID == node.ID {
		bc = session.BookingContext
	} else {
		bc.Step = "ask_date"
	}

	sendAndSave := func(text string, quickReplies []string) {
		if err := sender.SendText(customerID, text, quickReplies); err != nil {
			log.Printf("[BookingNode] Failed to send message: %v", err)
		}
		now := time.Now()
		msg := &message.Message{
			ID: uuid.New().String(), ConversationID: conversationID,
			Content: text, Sender: "agent", Status: "sent", Timestamp: now,
		}
		s.messageRepo.Create(msg)
		s.hub.BroadcastToTenant(tenantID, realtime.Message{
			Type:    "new_message",
			Payload: map[string]interface{}{"conversationId": conversationID, "message": msg},
		})
	}

	saveSession := func() {
		session.BookingContext = bc
		if err := s.nodeRepo.UpsertSession(session); err != nil {
			log.Printf("[BookingNode] failed to save session: %v", err)
		}
	}

	switch bc.Step {
	case "ask_date":
		sendAndSave("📅 กรุณาระบุวันที่ต้องการนัด (เช่น 2026-03-15)", nil)
		bc.Step = "ask_slot"
		saveSession()

	case "ask_slot":
		// Parse date from customer reply
		dateStr := strings.TrimSpace(messageText)
		log.Printf("[BookingNode] ask_slot: received date input '%s'", dateStr)
		date, parseErr := time.ParseInLocation("2006-01-02", dateStr, loc)
		if parseErr != nil {
			log.Printf("[BookingNode] ask_slot: date parse error: %v", parseErr)
			sendAndSave("❌ รูปแบบวันที่ไม่ถูกต้อง กรุณาระบุในรูปแบบ YYYY-MM-DD เช่น 2026-03-15", nil)
			return
		}
		if date.Before(time.Now().In(loc).Truncate(24 * time.Hour)) {
			log.Printf("[BookingNode] ask_slot: date is in the past")
			sendAndSave("❌ ไม่สามารถจองวันที่ผ่านมาแล้ว กรุณาเลือกวันที่ในอนาคต", nil)
			return
		}

		log.Printf("[BookingNode] ask_slot: fetching free slots for tenant=%s date=%s", tenantID, dateStr)
		slots, slotsErr := s.bookingService.GetFreeSlots(tenantID, date)
		if slotsErr != nil || len(slots) == 0 {
			sendAndSave(fmt.Sprintf("😔 ไม่มีคิวว่างในวันที่ %s กรุณาเลือกวันอื่น", dateStr), nil)
			bc.Step = "ask_slot"
			saveSession()
			return
		}

		bc.Date = dateStr
		bc.Step = "ask_name"

		// Build quick replies for slots
		var slotLabels []string
		for _, sl := range slots {
			label := sl.StartTime.In(loc).Format("15:04") + "-" + sl.EndTime.In(loc).Format("15:04")
			slotLabels = append(slotLabels, label)
			if len(slotLabels) >= 10 {
				break
			}
		}

		bc.Step = "confirm_slot"
		saveSession()
		sendAndSave(fmt.Sprintf("🕐 คิวว่างในวันที่ %s\nกรุณาเลือกเวลา:", dateStr), slotLabels)

	case "confirm_slot":
		// Parse slot from customer reply (format HH:MM-HH:MM)
		parts := strings.Split(strings.TrimSpace(messageText), "-")
		if len(parts) != 2 {
			sendAndSave("❌ กรุณาเลือกเวลาจากตัวเลือกที่มี", nil)
			return
		}
		bc.SlotStart = strings.TrimSpace(parts[0])
		bc.SlotEnd = strings.TrimSpace(parts[1])
		bc.Step = "ask_name"
		saveSession()
		sendAndSave("👤 กรุณาระบุชื่อ-นามสกุล ผู้ที่ต้องการนัด", nil)

	case "ask_name":
		bc.Name = strings.TrimSpace(messageText)
		if bc.Name == "" {
			sendAndSave("❌ กรุณาระบุชื่อ-นามสกุล", nil)
			return
		}
		bc.Step = "ask_phone"
		saveSession()
		sendAndSave("📱 กรุณาระบุเบอร์โทรศัพท์", nil)

	case "ask_phone":
		bc.Phone = strings.TrimSpace(messageText)
		if bc.Phone == "" {
			sendAndSave("❌ กรุณาระบุเบอร์โทรศัพท์", nil)
			return
		}

		// Parse times
		startStr := bc.Date + "T" + bc.SlotStart + ":00"
		endStr := bc.Date + "T" + bc.SlotEnd + ":00"
		startTime, _ := time.ParseInLocation("2006-01-02T15:04:05", startStr, loc)
		endTime, _ := time.ParseInLocation("2006-01-02T15:04:05", endStr, loc)

		var recordID string

		if bc.BookingType == "spa_booking" && s.spaBookingService != nil {
			// Create Spa Booking
			sb := &spabooking.SpaBooking{
				TenantID:       tenantID,
				CustomerName:   bc.Name,
				CustomerPhone:  bc.Phone,
				ConversationID: conversationID,
				BookingDate:    bc.Date,
				StartTime:      startTime,
				EndTime:        endTime,
				Status:         "booked",
				Notes:          "จองผ่าน LINE Bot",
			}
			if createErr := s.spaBookingService.Create(sb); createErr != nil {
				log.Printf("[BookingNode] Failed to create spa booking: %v", createErr)
				sendAndSave("❌ เกิดข้อผิดพลาดในการจอง กรุณาลองใหม่อีกครั้ง", nil)
				return
			}
			recordID = sb.ID
			log.Printf("[BookingNode] Spa booking created: id=%s for %s on %s %s-%s", recordID, bc.Name, bc.Date, bc.SlotStart, bc.SlotEnd)
		} else if s.appointmentService != nil {
			// Create Appointment (clinic)
			appt := &appointment.Appointment{
				TenantID:        tenantID,
				ConversationID:  conversationID,
				AppointmentDate: bc.Date,
				StartTime:       startTime,
				EndTime:         endTime,
				Status:          "pending",
				PatientName:     bc.Name,
				Notes:           fmt.Sprintf("จองผ่าน LINE Bot\nโทร: %s", bc.Phone),
			}
			if createErr := s.appointmentService.Create(appt); createErr != nil {
				log.Printf("[BookingNode] Failed to create appointment: %v", createErr)
				sendAndSave("❌ เกิดข้อผิดพลาดในการจอง กรุณาลองใหม่อีกครั้ง", nil)
				return
			}
			recordID = appt.ID
			log.Printf("[BookingNode] Appointment created: id=%s for %s on %s %s-%s", recordID, bc.Name, bc.Date, bc.SlotStart, bc.SlotEnd)
		} else {
			// Fallback: create in bookings table (Google Calendar)
			b := &booking.Booking{
				TenantID:       tenantID,
				ConversationID: conversationID,
				Title:          "นัดหมาย: " + bc.Name,
				Description:    "จองผ่าน Bot",
				CustomerName:   bc.Name,
				CustomerPhone:  bc.Phone,
				StartTime:      startTime,
				EndTime:        endTime,
				ChannelType:    sender.ChannelType(),
				ChannelName:    sender.ChannelName(),
				Status:         "confirmed",
			}
			if createErr := s.bookingService.CreateBooking(tenantID, b); createErr != nil {
				log.Printf("[BookingNode] Failed to create booking: %v", createErr)
				sendAndSave("❌ เกิดข้อผิดพลาดในการจอง กรุณาลองใหม่อีกครั้ง", nil)
				return
			}
			recordID = b.ID
			log.Printf("[BookingNode] Booking created: id=%s for %s on %s %s-%s", recordID, bc.Name, bc.Date, bc.SlotStart, bc.SlotEnd)
		}

		// Delete flow session
		s.nodeRepo.DeleteSession(conversationID)

		// Send confirmation via channel sender (LINE Flex or Facebook text fallback)
		flexContents := s.buildBookingFlexMessage(bc, recordID)
		if flexErr := sender.SendFlexMessage(customerID, "ยืนยันนัดหมาย", flexContents); flexErr != nil {
			log.Printf("[BookingNode] Failed to send Flex confirmation: %v", flexErr)
			// Fallback: send plain text
			confirmMsg := fmt.Sprintf(
				"✅ จองนัดหมายสำเร็จ!\n\n"+
					"📅 วันที่: %s\n"+
					"🕐 เวลา: %s - %s\n"+
					"👤 ชื่อ: %s\n"+
					"📱 โทร: %s\n\n"+
					"กรุณารอยืนยันจากทางร้าน",
				bc.Date, bc.SlotStart, bc.SlotEnd, bc.Name, bc.Phone)
			sendAndSave(confirmMsg, nil)
		} else {
			// Save flex message to DB
			msgText := fmt.Sprintf("[นัดหมาย] %s วันที่ %s เวลา %s-%s", bc.Name, bc.Date, bc.SlotStart, bc.SlotEnd)
			now := time.Now()
			flexMsg := &message.Message{
				ID: uuid.New().String(), ConversationID: conversationID,
				Content: msgText, Sender: "agent", Status: "sent", Timestamp: now,
			}
			s.messageRepo.Create(flexMsg)
			s.hub.BroadcastToTenant(tenantID, realtime.Message{
				Type:    "new_message",
				Payload: map[string]interface{}{"conversationId": conversationID, "message": flexMsg},
			})
		}
	}
}

// buildBookingFlexMessage builds a LINE Flex Message with confirm/reject buttons for a booking
func (s *Service) buildBookingFlexMessage(bc *BookingContext, recordID string) map[string]interface{} {
	typeLabel := "นัดหมายคลินิก"
	if bc.BookingType == "spa_booking" {
		typeLabel = "จองสปา"
	}

	confirmText := fmt.Sprintf("ยืนยันนัดหมาย:%s", recordID)
	rejectText := fmt.Sprintf("ปฏิเสธนัดหมาย:%s", recordID)

	return map[string]interface{}{
		"type": "bubble",
		"body": map[string]interface{}{
			"type":   "box",
			"layout": "vertical",
			"contents": []interface{}{
				map[string]interface{}{
					"type":   "text",
					"text":   fmt.Sprintf("📅 %s", typeLabel),
					"weight": "bold",
					"size":   "xl",
					"color":  "#1DB446",
				},
				map[string]interface{}{
					"type":    "box",
					"layout":  "vertical",
					"margin":  "lg",
					"spacing": "sm",
					"contents": []interface{}{
						map[string]interface{}{
							"type":   "box",
							"layout": "horizontal",
							"contents": []interface{}{
								map[string]interface{}{"type": "text", "text": "วันที่", "size": "sm", "color": "#555555", "flex": 0},
								map[string]interface{}{"type": "text", "text": bc.Date, "size": "sm", "color": "#111111", "align": "end"},
							},
						},
						map[string]interface{}{
							"type":   "box",
							"layout": "horizontal",
							"contents": []interface{}{
								map[string]interface{}{"type": "text", "text": "เวลา", "size": "sm", "color": "#555555", "flex": 0},
								map[string]interface{}{"type": "text", "text": fmt.Sprintf("%s - %s น.", bc.SlotStart, bc.SlotEnd), "size": "sm", "color": "#111111", "align": "end"},
							},
						},
						map[string]interface{}{
							"type":   "box",
							"layout": "horizontal",
							"contents": []interface{}{
								map[string]interface{}{"type": "text", "text": "ชื่อ", "size": "sm", "color": "#555555", "flex": 0},
								map[string]interface{}{"type": "text", "text": bc.Name, "size": "sm", "color": "#111111", "align": "end"},
							},
						},
						map[string]interface{}{
							"type":   "box",
							"layout": "horizontal",
							"contents": []interface{}{
								map[string]interface{}{"type": "text", "text": "โทร", "size": "sm", "color": "#555555", "flex": 0},
								map[string]interface{}{"type": "text", "text": bc.Phone, "size": "sm", "color": "#111111", "align": "end"},
							},
						},
					},
				},
			},
		},
		"footer": map[string]interface{}{
			"type":    "box",
			"layout":  "vertical",
			"spacing": "sm",
			"contents": []interface{}{
				map[string]interface{}{
					"type":   "button",
					"style":  "primary",
					"color":  "#1DB446",
					"height": "sm",
					"action": map[string]interface{}{
						"type":  "message",
						"label": "✅ ยืนยันนัดหมาย",
						"text":  confirmText,
					},
				},
				map[string]interface{}{
					"type":   "button",
					"style":  "secondary",
					"height": "sm",
					"margin": "sm",
					"action": map[string]interface{}{
						"type":  "message",
						"label": "❌ ยกเลิกนัดหมาย",
						"text":  rejectText,
					},
				},
			},
			"flex": 0,
		},
	}
}

// sendTelegramNotification sends a message via Telegram Bot API
func (s *Service) sendTelegramNotification(botToken, chatID, message string) {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	body := map[string]string{
		"chat_id": chatID,
		"text":    message,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		log.Printf("[GreetingFlow] Failed to marshal Telegram payload: %v", err)
		return
	}
	resp, err := http.Post(apiURL, "application/json", bytes.NewReader(jsonBody))
	if err != nil {
		log.Printf("[GreetingFlow] Failed to send Telegram notification: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		var respBody []byte
		respBody, _ = io.ReadAll(resp.Body)
		log.Printf("[GreetingFlow] Telegram API returned status %d: %s", resp.StatusCode, string(respBody))
	} else {
		log.Printf("[GreetingFlow] Telegram notification sent successfully")
	}
}

// sendNodeMessage sends a flow node's content via the channel's MessageSender
func (s *Service) sendNodeMessage(sender MessageSender, customerID, conversationID string, node *FlowNode) error {
	tenantID := sender.TenantID()

	switch node.NodeType {
	case "imagemap":
		// Imagemap is LINE-specific; for Facebook, fall back to text with alt text
		if sender.ChannelType() == "line" {
			ls := sender.(*lineSender)
			imgmap := &line.ImagemapMessage{
				BaseURL:     node.ImagemapData.BaseURL,
				AltText:     node.ImagemapData.AltText,
				MessageText: node.ImagemapData.MessageText,
				BaseSize:    line.ImagemapSize{Width: node.ImagemapData.BaseSize.Width, Height: node.ImagemapData.BaseSize.Height},
			}
			for _, a := range node.ImagemapData.Actions {
				imgmap.Actions = append(imgmap.Actions, line.ImagemapAction{
					Type: a.Type,
					Text: a.Text,
					Area: line.ImagemapArea{X: a.Area.X, Y: a.Area.Y, Width: a.Area.Width, Height: a.Area.Height},
				})
			}
			if err := ls.client.PushImagemapMessage(customerID, imgmap); err != nil {
				return err
			}
		} else {
			// Facebook fallback: send alt text as plain text
			if node.ImagemapData.AltText != "" {
				if err := sender.SendText(customerID, node.ImagemapData.AltText, nil); err != nil {
					return err
				}
			}
		}
		// Save to DB
		now := time.Now()
		msg := &message.Message{
			ID:             uuid.New().String(),
			ConversationID: conversationID,
			Content:        "[Imagemap] " + node.ImagemapData.AltText,
			Sender:         "agent",
			Status:         "sent",
			Timestamp:      now,
		}
		s.messageRepo.Create(msg)
		s.hub.BroadcastToTenant(tenantID, realtime.Message{
			Type:    "new_message",
			Payload: map[string]interface{}{"conversationId": conversationID, "message": msg},
		})
	default: // "text"
		if node.MessageText != "" {
			if err := sender.SendText(customerID, node.MessageText, []string(node.QuickReplies)); err != nil {
				return err
			}
			now := time.Now()
			msg := &message.Message{
				ID:             uuid.New().String(),
				ConversationID: conversationID,
				Content:        node.MessageText,
				Sender:         "agent",
				Status:         "sent",
				Timestamp:      now,
			}
			s.messageRepo.Create(msg)
			s.hub.BroadcastToTenant(tenantID, realtime.Message{
				Type:    "new_message",
				Payload: map[string]interface{}{"conversationId": conversationID, "message": msg},
			})
		}
		if node.ImageURL != "" && node.ImageURL != "-" {
			if err := sender.SendImage(customerID, node.ImageURL); err != nil {
				log.Printf("[GreetingFlow] Failed to send node image: %v", err)
			}
		}
	}

	log.Printf("[GreetingFlow] Sent node %s (type=%s) to %s", node.ID, node.NodeType, customerID)
	return nil
}
