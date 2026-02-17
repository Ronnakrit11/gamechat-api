package aiknowledge

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(tenantID string) ([]*AIKnowledgeFile, error) {
	return s.repo.List(tenantID)
}

func (s *Service) GetByID(tenantID, id string) (*AIKnowledgeFile, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) Create(item *AIKnowledgeFile) error {
	return s.repo.Create(item)
}

func (s *Service) UpdateContent(tenantID, id, content string) error {
	return s.repo.UpdateContent(tenantID, id, content)
}

func (s *Service) ToggleActive(tenantID, id string, isActive bool) error {
	return s.repo.ToggleActive(tenantID, id, isActive)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) ListActive(tenantID string) ([]*AIKnowledgeFile, error) {
	return s.repo.ListActive(tenantID)
}
