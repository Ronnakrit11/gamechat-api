package allergyalert

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(a *AllergyAlert) error {
	return s.repo.Create(a)
}

func (s *Service) ListByPatient(tenantID, patientID string) ([]*AllergyAlert, error) {
	return s.repo.ListByPatient(tenantID, patientID)
}

func (s *Service) Update(a *AllergyAlert) error {
	return s.repo.Update(a)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}
