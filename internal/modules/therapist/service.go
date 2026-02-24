package therapist

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(t *Therapist) error {
	return s.repo.Create(t)
}

func (s *Service) GetByID(tenantID, id string) (*Therapist, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID string) ([]*Therapist, error) {
	return s.repo.List(tenantID)
}

func (s *Service) ListByBranch(tenantID, branchID string) ([]*Therapist, error) {
	return s.repo.ListByBranch(tenantID, branchID)
}

func (s *Service) Update(t *Therapist) error {
	return s.repo.Update(t)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) SetSchedule(schedule *TherapistSchedule) error {
	return s.repo.SetSchedule(schedule)
}

func (s *Service) GetSchedules(therapistID string) ([]*TherapistSchedule, error) {
	return s.repo.GetSchedules(therapistID)
}
