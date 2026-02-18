package stockcount

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(sc *StockCount) error {
	return s.repo.Create(sc)
}

func (s *Service) Get(tenantID, id string) (*StockCount, error) {
	return s.repo.Get(tenantID, id)
}

func (s *Service) List(tenantID, status string) ([]*StockCount, error) {
	return s.repo.List(tenantID, status)
}

func (s *Service) Complete(tenantID, id, completedBy string) error {
	return s.repo.Complete(tenantID, id, completedBy)
}
