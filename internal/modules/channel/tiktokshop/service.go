package tiktokshop

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(tenantID string) ([]*TikTokShopAccount, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Create(tenantID, name, appKey, appSecret string) (*TikTokShopAccount, error) {
	if name == "" || appKey == "" || appSecret == "" {
		return nil, errors.New("name, app_key, and app_secret are required")
	}

	account := &TikTokShopAccount{
		ID:        uuid.New().String(),
		TenantID:  tenantID,
		Name:      name,
		AppKey:    appKey,
		AppSecret: appSecret,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(account); err != nil {
		return nil, err
	}

	// Don't return secrets
	account.AppSecret = ""
	return account, nil
}

func (s *Service) GetByID(tenantID, id string) (*TikTokShopAccount, error) {
	account, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, err
	}

	// Don't return secrets
	account.AppSecret = ""
	account.AccessToken = ""
	account.RefreshToken = ""
	return account, nil
}

func (s *Service) GetByIDWithSecret(id string) (*TikTokShopAccount, error) {
	return s.repo.GetByIDWithSecret(id)
}

func (s *Service) Update(tenantID, id, name, appKey, appSecret string) (*TikTokShopAccount, error) {
	account, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, errors.New("account not found")
	}

	if name != "" {
		account.Name = name
	}
	if appKey != "" {
		account.AppKey = appKey
	}
	if appSecret != "" {
		account.AppSecret = appSecret
	}
	account.UpdatedAt = time.Now()

	if err := s.repo.Update(account); err != nil {
		return nil, err
	}

	// Don't return secrets
	account.AppSecret = ""
	account.AccessToken = ""
	account.RefreshToken = ""
	return account, nil
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) UpdateTokens(id, accessToken, refreshToken, shopID, shopCipher, shopName string, expiresIn int64) error {
	expiresAt := time.Now().Add(time.Duration(expiresIn) * time.Second)
	return s.repo.UpdateTokens(id, accessToken, refreshToken, shopID, shopCipher, shopName, expiresAt)
}

func (s *Service) GetConversationByID(id string) (*Conversation, error) {
	return s.repo.GetConversationByID(id)
}

func (s *Service) SendMessage(conversationID, content string) error {
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return errors.New("conversation not found")
	}

	account, err := s.repo.GetByIDWithSecret(conv.TikTokShopAccountID)
	if err != nil {
		return errors.New("TikTok Shop account not found")
	}

	// Create TikTok Shop client and send message
	client := NewClient(account.AppKey, account.AppSecret, account.AccessToken, account.ShopCipher)
	return client.SendMessage(conv.CustomerID, content)
}
