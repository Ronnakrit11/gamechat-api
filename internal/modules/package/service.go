package pkg

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(pkg *Package) error {
	return s.repo.Create(pkg)
}

func (s *Service) GetByID(id string) (*Package, error) {
	return s.repo.GetByID(id)
}

func (s *Service) List(tenantID string) ([]*Package, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(pkg *Package) error {
	return s.repo.Update(pkg)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
