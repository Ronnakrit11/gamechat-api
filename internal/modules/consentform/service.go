package consentform

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(cf *ConsentForm) error {
	if cf.Status == "" {
		cf.Status = "draft"
	}
	return s.repo.Create(cf)
}

func (s *Service) GetByID(id string) (*ConsentForm, error) {
	return s.repo.GetByID(id)
}

func (s *Service) List(tenantID string) ([]*ConsentForm, error) {
	return s.repo.List(tenantID)
}

func (s *Service) ListByPatient(tenantID, patientID string) ([]*ConsentForm, error) {
	return s.repo.ListByPatient(tenantID, patientID)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
