package facebook

import (
	"encoding/json"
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

// SendTemplateMessage sends a Messenger generic template "card": image + title +
// optional subtitle + optional web-link button. Used for broadcast "pretty card" messages.
func (s *Service) SendTemplateMessage(conversationID, imageURL, title, subtitle, buttonText, buttonURL string) error {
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
	_, err = client.SendGenericTemplate(conv.CustomerID, imageURL, title, subtitle, buttonText, buttonURL)
	if err != nil {
		return fmt.Errorf("failed to send template message: %w", err)
	}

	return nil
}

func (s *Service) GetOrCreateConversation(facebookPageID, customerID, customerName, tenantID string) (*Conversation, error) {
	return s.repo.GetOrCreateConversation(facebookPageID, customerID, customerName, tenantID)
}

func (s *Service) UpdateConversationLastMessage(conversationID, message string) error {
	return s.repo.UpdateConversationLastMessage(conversationID, message)
}

// GetPersistentMenu returns the stored persistent menu config for a page.
// Returns the menu items (empty if none), the enabled flag, and any error.
func (s *Service) GetPersistentMenu(id string) ([]PersistentMenuItem, bool, error) {
	menuJSON, enabled, err := s.repo.GetPersistentMenu(id)
	if err != nil {
		return nil, false, err
	}
	if menuJSON == "" || menuJSON == "null" {
		return []PersistentMenuItem{}, enabled, nil
	}
	var items []PersistentMenuItem
	if err := json.Unmarshal([]byte(menuJSON), &items); err != nil {
		return nil, enabled, err
	}
	return items, enabled, nil
}

// SetPersistentMenu stores the menu config locally and applies it to Facebook when enabled.
// When enabled is false, the menu is removed from Facebook (but config is still stored).
func (s *Service) SetPersistentMenu(id string, items []PersistentMenuItem, enabled bool) error {
	page, err := s.repo.GetByIDWithToken(id)
	if err != nil {
		return fmt.Errorf("failed to get facebook page: %w", err)
	}

	menuJSON := "[]"
	if items != nil {
		b, mErr := json.Marshal(items)
		if mErr != nil {
			return fmt.Errorf("failed to marshal menu: %w", mErr)
		}
		menuJSON = string(b)
	}

	// Apply to Facebook when enabled, remove when disabled
	client := NewClient(page.PageAccessToken, page.PageID)
	if enabled && len(items) > 0 {
		// Facebook requires the "Get Started" button to be set before persistent menu
		if err := client.SetGetStartedButton("GET_STARTED"); err != nil {
			return fmt.Errorf("failed to set Get Started button: %w", err)
		}
		if err := client.SetPersistentMenu(items); err != nil {
			return fmt.Errorf("failed to apply persistent menu to Facebook: %w", err)
		}
	} else {
		// Always attempt to clear the live menu when disabling (best-effort)
		_ = client.DeletePersistentMenu()
		enabled = false
		if len(items) == 0 {
			menuJSON = "[]"
		}
	}

	return s.repo.SetPersistentMenu(id, menuJSON, enabled)
}

// DeletePersistentMenu removes the menu from Facebook and clears the stored config.
func (s *Service) DeletePersistentMenu(id string) error {
	page, err := s.repo.GetByIDWithToken(id)
	if err != nil {
		return fmt.Errorf("failed to get facebook page: %w", err)
	}

	client := NewClient(page.PageAccessToken, page.PageID)
	_ = client.DeletePersistentMenu()

	return s.repo.SetPersistentMenu(id, "[]", false)
}
