package instagram

import "fmt"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(tenantID string) ([]*InstagramAccount, error) {
	return s.repo.List(tenantID)
}

func (s *Service) ListByUserID(userID string) ([]*InstagramAccount, error) {
	return s.repo.ListByUserID(userID)
}

// CheckPackageLimit checks if user has reached their package limit for Instagram accounts
func (s *Service) CheckPackageLimit(userID string) (int, int, error) {
	accounts, err := s.repo.ListByUserID(userID)
	if err != nil {
		return 0, 0, err
	}
	currentCount := len(accounts)

	var maxAllowed int
	query := `
		SELECT COALESCE(p.max_instagram_accounts, 0)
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

func (s *Service) GetByID(id string) (*InstagramAccount, error) {
	return s.repo.GetByID(id)
}

func (s *Service) GetByInstagramAccountID(instagramAccountID string) (*InstagramAccount, error) {
	return s.repo.GetByInstagramAccountID(instagramAccountID)
}

func (s *Service) Upsert(account *InstagramAccount) error {
	return s.repo.Upsert(account)
}

func (s *Service) Create(account *InstagramAccount) error {
	return s.repo.Create(account)
}

func (s *Service) Update(account *InstagramAccount) error {
	return s.repo.Update(account)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}

// SendMessageByConversation replies in an Instagram conversation (text, or image with optional caption).
func (s *Service) SendMessageByConversation(conversationID, text, imageURL string) error {
	accountID, customerID, err := s.repo.GetConversationTarget(conversationID)
	if err != nil {
		return fmt.Errorf("failed to get conversation: %w", err)
	}
	if accountID == "" {
		return fmt.Errorf("conversation is not from Instagram")
	}
	account, err := s.repo.GetByID(accountID)
	if err != nil {
		return fmt.Errorf("failed to get instagram account: %w", err)
	}
	client := NewClient(account.AccessToken, account.InstagramAccountID)
	if imageURL != "" {
		if _, err := client.SendImageMessage(customerID, imageURL); err != nil {
			return fmt.Errorf("failed to send image: %w", err)
		}
		if text != "" {
			if _, err := client.SendMessage(customerID, text); err != nil {
				return fmt.Errorf("failed to send caption: %w", err)
			}
		}
		return nil
	}
	if _, err := client.SendMessage(customerID, text); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	return nil
}

func (s *Service) SendMessage(accountID, recipientID, text string) error {
	account, err := s.repo.GetByID(accountID)
	if err != nil {
		return err
	}

	client := NewClient(account.AccessToken, account.InstagramAccountID)
	_, err = client.SendMessage(recipientID, text)
	return err
}
