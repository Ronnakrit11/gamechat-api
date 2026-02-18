package payment

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(p *Payment) error {
	return s.repo.Create(p)
}

func (s *Service) GetByID(tenantID, id string) (*Payment, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID, startDate, endDate, method string) ([]*Payment, error) {
	return s.repo.List(tenantID, startDate, endDate, method)
}

func (s *Service) GetDailySettlement(tenantID, date string) (*DailySettlement, error) {
	return s.repo.GetDailySettlement(tenantID, date)
}

func (s *Service) CloseSettlement(tenantID, date, closedBy, notes string) (*DailySettlement, error) {
	return s.repo.CloseSettlement(tenantID, date, closedBy, notes)
}
