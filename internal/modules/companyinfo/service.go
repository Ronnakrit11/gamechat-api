package companyinfo

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(tenantID string) (*CompanyInfo, error) {
	return s.repo.Get(tenantID)
}

func (s *Service) Upsert(info *CompanyInfo) error {
	return s.repo.Upsert(info)
}
