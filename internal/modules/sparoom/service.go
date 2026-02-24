package sparoom

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(r *SpaRoom) error                  { return s.repo.Create(r) }
func (s *Service) GetByID(tid, id string) (*SpaRoom, error) { return s.repo.GetByID(tid, id) }
func (s *Service) List(tid string) ([]*SpaRoom, error)      { return s.repo.List(tid) }
func (s *Service) ListByBranch(tid, bid string) ([]*SpaRoom, error) {
	return s.repo.ListByBranch(tid, bid)
}
func (s *Service) Update(r *SpaRoom) error     { return s.repo.Update(r) }
func (s *Service) Delete(tid, id string) error { return s.repo.Delete(tid, id) }
