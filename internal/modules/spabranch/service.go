package spabranch

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(b *SpaBranch) error {
	return s.repo.Create(b)
}

func (s *Service) GetByID(tenantID, id string) (*SpaBranch, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID string) ([]*SpaBranch, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(b *SpaBranch) error {
	return s.repo.Update(b)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}
