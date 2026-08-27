package botdefaults

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(tenantID string) ([]*BotDefault, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Upsert(item *BotDefault) error {
	return s.repo.Upsert(item)
}
