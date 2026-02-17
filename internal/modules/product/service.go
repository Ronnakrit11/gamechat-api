package product

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(p *Product) error {
	return s.repo.Create(p)
}

func (s *Service) GetByID(id string) (*Product, error) {
	return s.repo.GetByID(id)
}

func (s *Service) List(tenantID string) ([]*Product, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(p *Product) error {
	return s.repo.Update(p)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
