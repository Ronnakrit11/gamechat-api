package finance

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(tx *Transaction) error {
	if tx.PaymentMethod == "" {
		tx.PaymentMethod = "cash"
	}
	if tx.TransactionDate == "" {
		tx.TransactionDate = "now"
	}
	return s.repo.Create(tx)
}

func (s *Service) GetByID(tenantID, id string) (*Transaction, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID, txType, startDate, endDate, categoryID string) ([]*Transaction, error) {
	return s.repo.List(tenantID, txType, startDate, endDate, categoryID)
}

func (s *Service) Update(tx *Transaction) error {
	return s.repo.Update(tx)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) GetSummary(tenantID, startDate, endDate string) (*Summary, error) {
	return s.repo.GetSummary(tenantID, startDate, endDate)
}

func (s *Service) GetDashboardStats(tenantID string) (*DashboardStats, error) {
	return s.repo.GetDashboardStats(tenantID)
}
