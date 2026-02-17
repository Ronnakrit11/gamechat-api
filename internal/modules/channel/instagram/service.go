package instagram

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

func (s *Service) Create(account *InstagramAccount) error {
	return s.repo.Create(account)
}

func (s *Service) Update(account *InstagramAccount) error {
	return s.repo.Update(account)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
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
