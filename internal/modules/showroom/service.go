package showroom

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(sh *Showroom) error                        { return s.repo.Create(sh) }
func (s *Service) GetByID(tenantID, id string) (*Showroom, error)   { return s.repo.GetByID(tenantID, id) }
func (s *Service) List(tenantID string) ([]*Showroom, error)        { return s.repo.List(tenantID) }
func (s *Service) Update(sh *Showroom) error                        { return s.repo.Update(sh) }
func (s *Service) Delete(tenantID, id string) error                 { return s.repo.Delete(tenantID, id) }
