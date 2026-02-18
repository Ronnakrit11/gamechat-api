package treatment

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(t *TreatmentRecord) error {
	return s.repo.Create(t)
}

func (s *Service) GetByID(tenantID, id string) (*TreatmentRecord, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) ListByPatient(tenantID, patientID string) ([]*TreatmentRecord, error) {
	return s.repo.ListByPatient(tenantID, patientID)
}

func (s *Service) Update(t *TreatmentRecord) error {
	return s.repo.Update(t)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) AddImage(img *TreatmentImage) error {
	return s.repo.AddImage(img)
}

func (s *Service) ListImages(treatmentRecordID string) ([]*TreatmentImage, error) {
	return s.repo.ListImages(treatmentRecordID)
}

func (s *Service) DeleteImage(id string) error {
	return s.repo.DeleteImage(id)
}
