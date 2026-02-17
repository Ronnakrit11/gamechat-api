package aisettings

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(tenantID string) ([]*AISettings, error) {
	return s.repo.List(tenantID)
}

func (s *Service) GetByChannel(tenantID, channelType, channelID string) (*AISettings, error) {
	return s.repo.GetByChannel(tenantID, channelType, channelID)
}

func (s *Service) Upsert(item *AISettings) error {
	return s.repo.Upsert(item)
}

func (s *Service) GetAIAutoReplyEnabled(conversationID string) (bool, string, error) {
	return s.repo.GetAIAutoReplyEnabled(conversationID)
}

func (s *Service) UpdateAIAutoReplyEnabled(tenantID, conversationID string, enabled bool) error {
	return s.repo.UpdateAIAutoReplyEnabled(tenantID, conversationID, enabled)
}
