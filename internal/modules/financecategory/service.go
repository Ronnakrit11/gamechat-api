package financecategory

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(cat *FinanceCategory) error {
	if cat.IsActive == false && cat.Name != "" {
		cat.IsActive = true
	}
	return s.repo.Create(cat)
}

func (s *Service) GetByID(tenantID, id string) (*FinanceCategory, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID, catType string) ([]*FinanceCategory, error) {
	return s.repo.List(tenantID, catType)
}

func (s *Service) Update(cat *FinanceCategory) error {
	return s.repo.Update(cat)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}
