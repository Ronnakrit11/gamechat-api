package car

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(c *Car) error                                   { return s.repo.Create(c) }
func (s *Service) GetByID(tenantID, id string) (*Car, error)             { return s.repo.GetByID(tenantID, id) }
func (s *Service) List(tenantID, status, brand string) ([]*Car, error)   { return s.repo.List(tenantID, status, brand) }
func (s *Service) Update(c *Car) error                                   { return s.repo.Update(c) }
func (s *Service) Delete(tenantID, id string) error                      { return s.repo.Delete(tenantID, id) }
func (s *Service) UpdateStatus(tenantID, id, status string) error        { return s.repo.UpdateStatus(tenantID, id, status) }
