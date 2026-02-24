package labreport

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(l *LabResult) error {
	return s.repo.Create(l)
}

func (s *Service) ListByVisit(visitID string) ([]*LabResult, error) {
	return s.repo.ListByVisit(visitID)
}

func (s *Service) ListByPatient(tenantID, patientID string) ([]*LabResult, error) {
	return s.repo.ListByPatient(tenantID, patientID)
}

func (s *Service) Update(l *LabResult) error {
	return s.repo.Update(l)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}
