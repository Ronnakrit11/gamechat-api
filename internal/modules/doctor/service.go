package doctor

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(d *Doctor) error {
	return s.repo.Create(d)
}

func (s *Service) GetByID(tenantID, id string) (*Doctor, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID string) ([]*Doctor, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(d *Doctor) error {
	return s.repo.Update(d)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}
