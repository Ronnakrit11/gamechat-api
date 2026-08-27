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

func (s *Service) GetByChannel(tenantID, channelType, channelID string) (*BotDefault, error) {
	return s.repo.GetByChannel(tenantID, channelType, channelID)
}

func (s *Service) Upsert(item *BotDefault) error {
	return s.repo.Upsert(item)
}

func (s *Service) ApplyToExisting(tenantID, channelType, channelID string, botEnabled, aiEnabled bool) (int64, error) {
	return s.repo.ApplyToExisting(tenantID, channelType, channelID, botEnabled, aiEnabled)
}
