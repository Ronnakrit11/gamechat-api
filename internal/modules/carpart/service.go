package carpart

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(p *CarPart) error                        { return s.repo.Create(p) }
func (s *Service) GetByID(tenantID, id string) (*CarPart, error)  { return s.repo.GetByID(tenantID, id) }
func (s *Service) List(tenantID string) ([]*CarPart, error)       { return s.repo.List(tenantID) }
func (s *Service) Update(p *CarPart) error                        { return s.repo.Update(p) }
func (s *Service) Delete(tenantID, id string) error               { return s.repo.Delete(tenantID, id) }
func (s *Service) AdjustStock(tenantID, id string, qty float64) error { return s.repo.AdjustStock(tenantID, id, qty) }
