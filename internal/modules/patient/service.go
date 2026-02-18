package patient

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(p *Patient) error {
	return s.repo.Create(p)
}

func (s *Service) GetByID(tenantID, id string) (*Patient, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) List(tenantID string) ([]*Patient, error) {
	return s.repo.List(tenantID)
}

func (s *Service) Search(tenantID, keyword string) ([]*Patient, error) {
	return s.repo.Search(tenantID, keyword)
}

func (s *Service) Update(p *Patient) error {
	return s.repo.Update(p)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) LinkConversation(patientID, conversationID string) error {
	return s.repo.LinkConversation(patientID, conversationID)
}

func (s *Service) UnlinkConversation(patientID, conversationID string) error {
	return s.repo.UnlinkConversation(patientID, conversationID)
}

func (s *Service) GetByConversation(conversationID string) (*Patient, error) {
	return s.repo.GetByConversation(conversationID)
}
