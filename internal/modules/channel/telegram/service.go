package telegram

import (
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo    *Repository
	manager *TelegramManager
}

func NewService(repo *Repository) *Service {
	manager := NewTelegramManager(repo)
	return &Service{
		repo:    repo,
		manager: manager,
	}
}

func (s *Service) GetManager() *TelegramManager {
	return s.manager
}

func (s *Service) StartAllAccounts() error {
	return s.manager.StartAllAccounts()
}

func (s *Service) Create(account *TelegramAccount) error {
	return s.repo.Create(account)
}

func (s *Service) List(tenantID string) ([]*TelegramAccount, error) {
	return s.repo.GetByTenantID(tenantID)
}

func (s *Service) ListByOwnerUserID(ownerUserID string) ([]*TelegramAccount, error) {
	return s.repo.GetByOwnerUserID(ownerUserID)
}

// CheckPackageLimit checks if user has reached their package limit for Telegram accounts
func (s *Service) CheckPackageLimit(userID string) (int, int, error) {
	accounts, err := s.repo.GetByOwnerUserID(userID)
	if err != nil {
		return 0, 0, err
	}
	currentCount := len(accounts)

	var maxAllowed int
	query := `
		SELECT COALESCE(p.max_telegram_accounts, 0)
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

func (s *Service) GetByID(id string) (*TelegramAccount, error) {
	return s.repo.GetByID(id)
}

func (s *Service) GetByUserID(userID int64) (*TelegramAccount, error) {
	return s.repo.GetByUserID(userID)
}

func (s *Service) GetByPhone(phone string) (*TelegramAccount, error) {
	return s.repo.GetByPhone(phone)
}

func (s *Service) UpdateSession(id string, sessionData []byte) error {
	return s.repo.UpdateSession(id, sessionData)
}

func (s *Service) Update(account *TelegramAccount) error {
	return s.repo.Update(account)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *Service) SendMessage(account *TelegramAccount, chatID int64, text string) error {
	// Use the manager's connected client instead of creating a new one
	return s.manager.SendMessage(account.ID, chatID, 0, text)
}

func (s *Service) SendPhoto(account *TelegramAccount, chatID int64, photoURL string, caption string) error {
	// For MTProto, we'll send as a message with the URL for now
	// Full photo upload requires more complex implementation
	message := caption
	if message == "" {
		message = photoURL
	} else {
		message = message + "\n" + photoURL
	}
	return s.SendMessage(account, chatID, message)
}

func (s *Service) GetOrCreateConversation(telegramAccountID string, chatID int64, customerID, customerName, customerAvatar, tenantID string) (*Conversation, error) {
	return s.repo.GetOrCreateConversation(telegramAccountID, chatID, customerID, customerName, customerAvatar, tenantID)
}

func (s *Service) CreateMessage(conversationID, content, imageURL, sender string) (*Message, error) {
	msg := &Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        content,
		ImageURL:       imageURL,
		Sender:         sender,
		Status:         "sent",
		Timestamp:      time.Now(),
	}

	if err := s.repo.CreateMessage(msg); err != nil {
		return nil, err
	}

	return msg, nil
}

func (s *Service) UpdateLastMessage(conversationID, lastMessage string) error {
	return s.repo.UpdateLastMessage(conversationID, lastMessage)
}

func (s *Service) GetConversationByID(id string) (*Conversation, error) {
	return s.repo.GetConversationByID(id)
}

func (s *Service) SendMessageByConversation(conversationID, text string) error {
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return err
	}

	account, err := s.repo.GetByID(conv.TelegramAccountID)
	if err != nil {
		return err
	}

	return s.SendMessage(account, conv.ChatID, text)
}

func (s *Service) SendPhotoByConversation(conversationID, photoURL, caption string) error {
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return err
	}

	account, err := s.repo.GetByID(conv.TelegramAccountID)
	if err != nil {
		return err
	}

	return s.SendPhoto(account, conv.ChatID, photoURL, caption)
}
