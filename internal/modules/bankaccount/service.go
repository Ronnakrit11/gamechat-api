package bankaccount

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ba *BankAccount) error {
	if ba.AccountType == "" {
		ba.AccountType = "savings"
	}
	return s.repo.Create(ba)
}

func (s *Service) GetByID(tenantID, id string) (*BankAccount, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID string) ([]*BankAccount, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(ba *BankAccount) error {
	return s.repo.Update(ba)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) AdjustBalance(tenantID, id string, delta float64) error {
	return s.repo.AdjustBalance(tenantID, id, delta)
}
