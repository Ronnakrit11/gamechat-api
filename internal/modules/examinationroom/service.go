package examinationroom

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(room *ExaminationRoom) error {
	return s.repo.Create(room)
}

func (s *Service) GetByID(tenantID, id string) (*ExaminationRoom, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID string) ([]*ExaminationRoom, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Update(room *ExaminationRoom) error {
	return s.repo.Update(room)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}
