package carcustomer

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(c *CarCustomer) error                          { return s.repo.Create(c) }
func (s *Service) GetByID(tenantID, id string) (*CarCustomer, error)    { return s.repo.GetByID(tenantID, id) }
func (s *Service) List(tenantID string) ([]*CarCustomer, error)         { return s.repo.List(tenantID) }
func (s *Service) Update(c *CarCustomer) error                          { return s.repo.Update(c) }
func (s *Service) Delete(tenantID, id string) error                     { return s.repo.Delete(tenantID, id) }
