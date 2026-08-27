package tag

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(tenantID string) ([]*Tag, error) {
	return s.repo.List(tenantID)
}

func (s *Service) GetByID(id, tenantID string) (*Tag, error) {
	return s.repo.GetByID(id, tenantID)
}

func (s *Service) Create(tenantID, name, color string) (*Tag, error) {
	if color == "" {
		color = "#6366f1"
	}
	tag := &Tag{
		TenantID: tenantID,
		Name:     name,
		Color:    color,
	}
	if err := s.repo.Create(tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *Service) Update(id, tenantID, name, color string) (*Tag, error) {
	tag, err := s.repo.GetByID(id, tenantID)
	if err != nil {
		return nil, err
	}
	tag.Name = name
	if color != "" {
		tag.Color = color
	}
	if err := s.repo.Update(tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *Service) Delete(id, tenantID string) error {
	return s.repo.Delete(id, tenantID)
}

func (s *Service) GetTagsByConversation(conversationID string) ([]*Tag, error) {
	return s.repo.GetTagsByConversation(conversationID)
}

func (s *Service) AddTagToConversation(conversationID, tagID string) error {
	return s.repo.AddTagToConversation(conversationID, tagID)
}

func (s *Service) RemoveTagFromConversation(conversationID, tagID string) error {
	return s.repo.RemoveTagFromConversation(conversationID, tagID)
}

func (s *Service) GetLineUserIDsByTag(tagID, tenantID string) ([]BroadcastTarget, error) {
	return s.repo.GetLineUserIDsByTag(tagID, tenantID)
}

func (s *Service) GetLineUserIDsAll(tenantID string) ([]BroadcastTarget, error) {
	return s.repo.GetLineUserIDsAll(tenantID)
}

func (s *Service) GetBroadcastTargetsByTag(tagID, tenantID, platform string) ([]ChannelBroadcastTarget, error) {
	return s.repo.GetBroadcastTargetsByTag(tagID, tenantID, platform)
}

func (s *Service) GetBroadcastTargetsAll(tenantID, platform string) ([]ChannelBroadcastTarget, error) {
	return s.repo.GetBroadcastTargetsAll(tenantID, platform)
}
