package clinic

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(c *Clinic) error {
	return s.repo.Create(c)
}

func (s *Service) GetByID(tenantID, id string) (*Clinic, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID string) ([]*Clinic, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(c *Clinic) error {
	return s.repo.Update(c)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

// Doctor junction
func (s *Service) AddDoctor(clinicID, doctorID string) error {
	return s.repo.AddDoctor(clinicID, doctorID)
}

func (s *Service) RemoveDoctor(clinicID, doctorID string) error {
	return s.repo.RemoveDoctor(clinicID, doctorID)
}

func (s *Service) ListDoctorIDs(clinicID string) ([]string, error) {
	return s.repo.ListDoctorIDs(clinicID)
}

// Patient junction
func (s *Service) AddPatient(clinicID, patientID string) error {
	return s.repo.AddPatient(clinicID, patientID)
}

func (s *Service) RemovePatient(clinicID, patientID string) error {
	return s.repo.RemovePatient(clinicID, patientID)
}

func (s *Service) ListPatientIDs(clinicID string) ([]string, error) {
	return s.repo.ListPatientIDs(clinicID)
}
