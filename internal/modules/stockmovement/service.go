package stockmovement

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(m *Movement) error {
	return s.repo.Create(m)
}

func (s *Service) Get(tenantID, id string) (*Movement, error) {
	return s.repo.Get(tenantID, id)
}

func (s *Service) List(tenantID, itemID, movType, startDate, endDate string) ([]*Movement, error) {
	return s.repo.List(tenantID, itemID, movType, startDate, endDate)
}
