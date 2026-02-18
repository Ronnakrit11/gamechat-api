package clinicservice

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(cs *ClinicService) error {
	return s.repo.Create(cs)
}

func (s *Service) GetByID(tenantID, id string) (*ClinicService, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID string) ([]*ClinicService, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(cs *ClinicService) error {
	return s.repo.Update(cs)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}
