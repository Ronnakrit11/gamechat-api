package waha

import (
	"errors"
	"fmt"
)

// ErrSessionInUse means the single WAHA Core session is already attached to an account.
var ErrSessionInUse = errors.New("session in use")

type Service struct {
	repo   *Repository
	client *Client
}

func NewService(repo *Repository, client *Client) *Service {
	return &Service{
		repo:   repo,
		client: client,
	}
}

func (s *Service) Create(tenantID, userID, name, webhookBaseURL string) (*WAHAAccount, error) {
	// WAHA Core only supports 'default' session
	sessionName := "default"
	webhookURL := fmt.Sprintf("%s/webhook/waha/%s", webhookBaseURL, sessionName)

	// The one WAHA session can back only one account (session_name is unique).
	// Check before touching WAHA: the failure cleanup below deletes the live
	// session, which must never happen to an account that already owns it.
	if existing, err := s.repo.GetBySessionName(sessionName); err == nil && existing != nil {
		if existing.TenantID == tenantID {
			return nil, fmt.Errorf("%w: บัญชี \"%s\" ใช้ WhatsApp (WAHA) อยู่แล้ว ลบบัญชีนั้นก่อนจึงจะเพิ่มใหม่ได้", ErrSessionInUse, existing.Name)
		}
		return nil, fmt.Errorf("%w: WhatsApp (WAHA) ถูกใช้งานโดยบัญชีอื่นแล้ว", ErrSessionInUse)
	}

	// Check if session exists and its status
	session, err := s.client.GetSession(sessionName)
	if err != nil {
		// Session doesn't exist, create it
		_, err = s.client.CreateSession(sessionName, webhookURL)
		if err != nil {
			return nil, fmt.Errorf("failed to create WAHA session: %w", err)
		}
	} else if session.Status == "STOPPED" {
		// Session exists but stopped, start it
		_, err = s.client.StartSession(sessionName, webhookURL)
		if err != nil {
			return nil, fmt.Errorf("failed to start WAHA session: %w", err)
		}
	}
	// If session is already running (SCAN_QR_CODE, WORKING, etc.), just use it

	// Save to database
	account := &WAHAAccount{
		TenantID:    tenantID,
		UserID:      userID,
		Name:        name,
		SessionName: sessionName,
		Status:      "pending",
	}

	if err := s.repo.Create(account); err != nil {
		// Try to cleanup WAHA session
		s.client.DeleteSession(sessionName)
		return nil, fmt.Errorf("failed to save account: %w", err)
	}

	return account, nil
}

func (s *Service) List(tenantID string) ([]*WAHAAccount, error) {
	return s.repo.List(tenantID)
}

func (s *Service) GetByID(id string) (*WAHAAccount, error) {
	return s.repo.GetByID(id)
}

func (s *Service) GetBySessionName(sessionName string) (*WAHAAccount, error) {
	return s.repo.GetBySessionName(sessionName)
}

func (s *Service) GetQRCode(id string) (string, error) {
	account, err := s.repo.GetByID(id)
	if err != nil {
		return "", fmt.Errorf("account not found: %w", err)
	}

	qr, err := s.client.GetQRCode(account.SessionName)
	if err != nil {
		return "", fmt.Errorf("failed to get QR code: %w", err)
	}

	return qr.Value, nil
}

func (s *Service) GetStatus(id string) (string, error) {
	account, err := s.repo.GetByID(id)
	if err != nil {
		return "", fmt.Errorf("account not found: %w", err)
	}

	session, err := s.client.GetSession(account.SessionName)
	if err != nil {
		return account.Status, nil // Return DB status if WAHA fails
	}

	// Update status in DB if different
	if session.Status != account.Status {
		s.repo.UpdateStatus(id, session.Status)
	}

	return session.Status, nil
}

func (s *Service) Delete(id string) error {
	account, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("account not found: %w", err)
	}

	// Delete from WAHA
	s.client.DeleteSession(account.SessionName)

	// Delete from database
	return s.repo.Delete(id)
}

func (s *Service) UpdateStatus(id, status string) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *Service) UpdatePhoneNumber(id, phoneNumber string) error {
	return s.repo.UpdatePhoneNumber(id, phoneNumber)
}

func (s *Service) SendMessage(accountID, chatID, text string) error {
	account, err := s.repo.GetByID(accountID)
	if err != nil {
		return fmt.Errorf("account not found: %w", err)
	}

	return s.client.SendTextMessage(account.SessionName, chatID, text)
}

func (s *Service) SendImage(accountID, chatID, imageURL, caption string) error {
	account, err := s.repo.GetByID(accountID)
	if err != nil {
		return fmt.Errorf("account not found: %w", err)
	}

	return s.client.SendImageMessage(account.SessionName, chatID, imageURL, caption)
}

func (s *Service) GetOrCreateConversation(wahaAccountID, customerID, customerName, tenantID string) (*Conversation, error) {
	return s.repo.GetOrCreateConversation(wahaAccountID, customerID, customerName, tenantID)
}

func (s *Service) UpdateConversationLastMessage(convID, lastMessage string) error {
	return s.repo.UpdateConversationLastMessage(convID, lastMessage)
}
