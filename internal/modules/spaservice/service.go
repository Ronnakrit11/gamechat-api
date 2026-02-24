package spaservice

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ss *SpaService) error                 { return s.repo.Create(ss) }
func (s *Service) GetByID(tid, id string) (*SpaService, error) { return s.repo.GetByID(tid, id) }
func (s *Service) List(tid string) ([]*SpaService, error)      { return s.repo.List(tid) }
func (s *Service) ListByBranch(tid, bid string) ([]*SpaService, error) {
	return s.repo.ListByBranch(tid, bid)
}
func (s *Service) Update(ss *SpaService) error { return s.repo.Update(ss) }
func (s *Service) Delete(tid, id string) error { return s.repo.Delete(tid, id) }
