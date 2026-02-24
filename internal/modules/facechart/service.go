package facechart

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(fc *FaceChart) error {
	return s.repo.Create(fc)
}

func (s *Service) ListByVisit(visitID string) ([]*FaceChart, error) {
	return s.repo.ListByVisit(visitID)
}

func (s *Service) Update(fc *FaceChart) error {
	return s.repo.Update(fc)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}
