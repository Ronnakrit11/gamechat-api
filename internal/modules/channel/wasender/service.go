package wasender

import (
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(tenantID, name, apiKey, webhookSecret, sessionID string) (*WaSenderAccount, error) {
	account := &WaSenderAccount{
		ID:            uuid.New().String(),
		TenantID:      tenantID,
		Name:          name,
		APIKey:        apiKey,
		WebhookSecret: webhookSecret,
		SessionID:     sessionID,
		Status:        "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.repo.Create(account); err != nil {
		return nil, err
	}

	// Don't return sensitive data
	account.APIKey = ""
	account.WebhookSecret = ""
	return account, nil
}

func (s *Service) GetByID(id string) (*WaSenderAccount, error) {
	return s.repo.GetByID(id)
}

func (s *Service) GetByIDWithSecret(id string) (*WaSenderAccount, error) {
	return s.repo.GetByIDWithSecret(id)
}

func (s *Service) List(tenantID string) ([]*WaSenderAccount, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(id, name, apiKey, webhookSecret, sessionID string) (*WaSenderAccount, error) {
	account, err := s.repo.GetByIDWithSecret(id)
	if err != nil {
		return nil, err
	}

	account.Name = name
	if apiKey != "" {
		account.APIKey = apiKey
	}
	if webhookSecret != "" {
		account.WebhookSecret = webhookSecret
	}
	if sessionID != "" {
		account.SessionID = sessionID
	}
	account.UpdatedAt = time.Now()

	if err := s.repo.Update(account); err != nil {
		return nil, err
	}

	// Don't return sensitive data
	account.APIKey = ""
	account.WebhookSecret = ""
	return account, nil
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *Service) SendMessage(accountID, to, text string) error {
	account, err := s.repo.GetByIDWithSecret(accountID)
	if err != nil {
		return err
	}

	client := NewClient(account.APIKey)
	_, err = client.SendTextMessage(to, text)
	return err
}

func (s *Service) SendImageMessage(accountID, to, imageURL, caption string) error {
	account, err := s.repo.GetByIDWithSecret(accountID)
	if err != nil {
		return err
	}

	client := NewClient(account.APIKey)
	_, err = client.SendImageMessage(to, imageURL, caption)
	return err
}

type MessageResult struct {
	ID             string
	ConversationID string
	Content        string
	ImageURL       string
	Sender         string
	Status         string
	CreatedAt      time.Time
}

func (s *Service) SendMessageByConversation(conversationID, content, imageURL string) (*MessageResult, error) {
	// Get conversation to find customer phone and account
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return nil, err
	}

	// Get account with API key
	account, err := s.repo.GetByIDWithSecret(conv.WaSenderAccountID)
	if err != nil {
		return nil, err
	}

	client := NewClient(account.APIKey)

	var resp *SendMessageResponse
	if imageURL != "" {
		resp, err = client.SendImageMessage(conv.CustomerPhone, imageURL, content)
	} else {
		resp, err = client.SendTextMessage(conv.CustomerPhone, content)
	}
	if err != nil {
		return nil, err
	}

	// Save message to database
	msg := &Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        content,
		ImageURL:       imageURL,
		Sender:         "agent",
		Status:         resp.Data.Status,
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessage(msg); err != nil {
		return nil, err
	}

	// Update conversation last message
	s.repo.UpdateConversationLastMessage(conversationID, content)

	return &MessageResult{
		ID:             msg.ID,
		ConversationID: msg.ConversationID,
		Content:        msg.Content,
		ImageURL:       msg.ImageURL,
		Sender:         msg.Sender,
		Status:         msg.Status,
		CreatedAt:      msg.CreatedAt,
	}, nil
}
