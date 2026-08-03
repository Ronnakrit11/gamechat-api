package facebook

import (
	"fmt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(page *FacebookPage) error {
	return s.repo.Create(page)
}

func (s *Service) List(tenantID string) ([]*FacebookPage, error) {
	return s.repo.List(tenantID)
}

func (s *Service) ListByUserID(userID string) ([]*FacebookPage, error) {
	return s.repo.ListByUserID(userID)
}

// CheckPackageLimit checks if user has reached their package limit for Facebook pages
// Returns: currentCount, maxAllowed, error
func (s *Service) CheckPackageLimit(userID string) (int, int, error) {
	// Get current count of Facebook pages for this user
	pages, err := s.repo.ListByUserID(userID)
	if err != nil {
		return 0, 0, err
	}
	currentCount := len(pages)

	// Get user's package limit
	var maxAllowed int
	query := `
		SELECT COALESCE(p.max_facebook_pages, 0)
		FROM users u
		LEFT JOIN packages p ON u.package_id = p.id
		WHERE u.id = $1
	`
	err = s.repo.db.DB.QueryRow(query, userID).Scan(&maxAllowed)
	if err != nil {
		// If no package found, allow unlimited (for owners)
		return currentCount, 0, nil
	}

	return currentCount, maxAllowed, nil
}

func (s *Service) GetByID(id string) (*FacebookPage, error) {
	return s.repo.GetByID(id)
}

func (s *Service) GetByPageID(pageID string) (*FacebookPage, error) {
	return s.repo.GetByPageID(pageID)
}

func (s *Service) GetByIDWithToken(id string) (*FacebookPage, error) {
	return s.repo.GetByIDWithToken(id)
}

func (s *Service) Update(page *FacebookPage) error {
	return s.repo.Update(page)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *Service) SendMessage(conversationID, content string) error {
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return fmt.Errorf("failed to get conversation: %w", err)
	}

	if conv.FacebookPageID == "" {
		return fmt.Errorf("conversation is not from Facebook Messenger")
	}

	page, err := s.repo.GetByIDWithToken(conv.FacebookPageID)
	if err != nil {
		return fmt.Errorf("failed to get facebook page: %w", err)
	}

	client := NewClient(page.PageAccessToken, page.PageID)
	_, err = client.SendMessage(conv.CustomerID, content)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

func (s *Service) SendImageMessage(conversationID, imageURL, caption string) error {
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return fmt.Errorf("failed to get conversation: %w", err)
	}

	if conv.FacebookPageID == "" {
		return fmt.Errorf("conversation is not from Facebook Messenger")
	}

	page, err := s.repo.GetByIDWithToken(conv.FacebookPageID)
	if err != nil {
		return fmt.Errorf("failed to get facebook page: %w", err)
	}

	client := NewClient(page.PageAccessToken, page.PageID)
	
	// Send image first
	_, err = client.SendImageMessage(conv.CustomerID, imageURL)
	if err != nil {
		return fmt.Errorf("failed to send image: %w", err)
	}

	// Send caption as separate text message if provided
	if caption != "" {
		_, err = client.SendMessage(conv.CustomerID, caption)
		if err != nil {
			return fmt.Errorf("failed to send caption: %w", err)
		}
	}

	return nil
}

func (s *Service) GetOrCreateConversation(facebookPageID, customerID, customerName, tenantID string) (*Conversation, error) {
	return s.repo.GetOrCreateConversation(facebookPageID, customerID, customerName, tenantID)
}

func (s *Service) UpdateConversationLastMessage(conversationID, message string) error {
	return s.repo.UpdateConversationLastMessage(conversationID, message)
}
