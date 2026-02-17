package whatsapp

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/channel/waha"
)

type Service struct {
	repo        *Repository
	wahaService *waha.Service
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SetWAHAService(wahaService *waha.Service) {
	s.wahaService = wahaService
}

func (s *Service) Create(tenantID, userID, name, phoneNumberID, businessAccountID, accessToken string) (*WhatsAppAccount, error) {
	account := &WhatsAppAccount{
		ID:                uuid.New().String(),
		TenantID:          tenantID,
		UserID:            userID,
		Name:              name,
		PhoneNumberID:     phoneNumberID,
		BusinessAccountID: businessAccountID,
		AccessToken:       accessToken,
		Status:            "active",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := s.repo.Create(account); err != nil {
		return nil, err
	}

	return account, nil
}

func (s *Service) List(tenantID string) ([]*WhatsAppAccount, error) {
	return s.repo.GetByTenantID(tenantID)
}

func (s *Service) ListByUserID(userID string) ([]*WhatsAppAccount, error) {
	return s.repo.ListByUserID(userID)
}

// CheckPackageLimit checks if user has reached their package limit for WhatsApp accounts
func (s *Service) CheckPackageLimit(userID string) (int, int, error) {
	accounts, err := s.repo.ListByUserID(userID)
	if err != nil {
		return 0, 0, err
	}
	currentCount := len(accounts)

	var maxAllowed int
	query := `
		SELECT COALESCE(p.max_whatsapp_accounts, 0)
		FROM users u
		LEFT JOIN packages p ON u.package_id = p.id
		WHERE u.id = $1
	`
	err = s.repo.db.DB.QueryRow(query, userID).Scan(&maxAllowed)
	if err != nil {
		return currentCount, 0, nil
	}

	return currentCount, maxAllowed, nil
}

func (s *Service) GetByID(id string) (*WhatsAppAccount, error) {
	return s.repo.GetByID(id)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *Service) Update(id, name, phoneNumberID, businessAccountID, accessToken string) (*WhatsAppAccount, error) {
	account, err := s.repo.GetByIDWithSecret(id)
	if err != nil {
		return nil, err
	}

	account.Name = name
	account.PhoneNumberID = phoneNumberID
	account.BusinessAccountID = businessAccountID
	if accessToken != "" {
		account.AccessToken = accessToken
	}
	account.UpdatedAt = time.Now()

	if err := s.repo.Update(account); err != nil {
		return nil, err
	}

	return account, nil
}

func (s *Service) SendMessage(conversationID, content string) (*Message, error) {
	// Get conversation
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return nil, err
	}

	// Check if this is a WAHA conversation
	if conv.WAHAAccountID != "" && s.wahaService != nil {
		// Send via WAHA
		err = s.wahaService.SendMessage(conv.WAHAAccountID, conv.CustomerID, content)
		if err != nil {
			return nil, fmt.Errorf("failed to send WAHA message: %w", err)
		}
	} else if conv.WhatsAppAccountID != "" {
		// Send via Official WhatsApp API
		account, err := s.repo.GetByIDWithSecret(conv.WhatsAppAccountID)
		if err != nil {
			return nil, err
		}

		client := NewClient(account.AccessToken, account.PhoneNumberID)
		_, err = client.SendTextMessage(conv.CustomerID, content)
		if err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("conversation is not from WhatsApp")
	}

	// Save message
	message := &Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        content,
		Sender:         "agent",
		Status:         "sent",
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessage(message); err != nil {
		return nil, err
	}

	// Update conversation
	s.repo.UpdateConversationLastMessage(conversationID, content)

	return message, nil
}

func (s *Service) SendImageMessage(conversationID, imageURL, caption string) (*Message, error) {
	// Get conversation
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return nil, err
	}

	// Check if this is a WAHA conversation
	if conv.WAHAAccountID != "" && s.wahaService != nil {
		// Send via WAHA
		err = s.wahaService.SendImage(conv.WAHAAccountID, conv.CustomerID, imageURL, caption)
		if err != nil {
			return nil, fmt.Errorf("failed to send WAHA image: %w", err)
		}
	} else if conv.WhatsAppAccountID != "" {
		// Send via Official WhatsApp API
		account, err := s.repo.GetByIDWithSecret(conv.WhatsAppAccountID)
		if err != nil {
			return nil, err
		}

		client := NewClient(account.AccessToken, account.PhoneNumberID)
		_, err = client.SendImageMessage(conv.CustomerID, imageURL, caption)
		if err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("conversation is not from WhatsApp")
	}

	// Save message with image URL
	content := "[Image]"
	if caption != "" {
		content = caption
	}
	message := &Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        content,
		ImageURL:       imageURL,
		Sender:         "agent",
		Status:         "sent",
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessageWithImage(message); err != nil {
		return nil, err
	}

	// Update conversation
	s.repo.UpdateConversationLastMessage(conversationID, content)

	return message, nil
}
