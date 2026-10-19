package opdvisit

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(v *OPDVisit) error {
	return s.repo.Create(v)
}

func (s *Service) GetByID(tenantID, id string) (*OPDVisit, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID, date, patientID, status string) ([]*OPDVisit, error) {
	return s.repo.List(tenantID, date, patientID, status)
}

func (s *Service) Update(v *OPDVisit) error {
	return s.repo.Update(v)
}

func (s *Service) UpdateStatus(tenantID, id, status string) error {
	return s.repo.UpdateStatus(tenantID, id, status)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) AddService(vs *OPDVisitService) error {
	return s.repo.AddService(vs)
}

func (s *Service) ListServices(visitID string) ([]*OPDVisitService, error) {
	return s.repo.ListServices(visitID)
}

func (s *Service) DeleteService(visitID, serviceItemID string) error {
	return s.repo.DeleteService(visitID, serviceItemID)
}

func (s *Service) CompleteWithAutoDF(tenantID, visitID string, pay PaymentInfo) (float64, error) {
	return s.repo.CompleteWithAutoDF(tenantID, visitID, pay)
}

func (s *Service) GetTimeline(tenantID, patientID string) ([]*OPDVisit, error) {
	return s.repo.GetTimeline(tenantID, patientID)
}
