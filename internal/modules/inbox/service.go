package inbox

import (
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(tenantID, status, lineAccountID string) ([]*Conversation, error) {
	conversations, err := s.repo.List(tenantID, status, lineAccountID)
	if err != nil {
		return nil, err
	}

	// Fetch tags for all conversations
	if len(conversations) > 0 {
		ids := make([]string, len(conversations))
		for i, c := range conversations {
			ids[i] = c.ID
		}
		tagsMap, err := s.repo.GetTagsForConversations(ids)
		if err == nil {
			for _, c := range conversations {
				if tags, ok := tagsMap[c.ID]; ok {
					c.Tags = tags
				}
			}
		}
	}

	return conversations, nil
}

func (s *Service) ListByUserID(userID, status string) ([]*Conversation, error) {
	conversations, err := s.repo.ListByUserID(userID, status)
	if err != nil {
		return nil, err
	}

	// Fetch tags for all conversations
	if len(conversations) > 0 {
		ids := make([]string, len(conversations))
		for i, c := range conversations {
			ids[i] = c.ID
		}
		tagsMap, err := s.repo.GetTagsForConversations(ids)
		if err == nil {
			for _, c := range conversations {
				if tags, ok := tagsMap[c.ID]; ok {
					c.Tags = tags
				}
			}
		}
	}

	return conversations, nil
}

func (s *Service) ListForAdmin(tenantID string, lineAccountIDs, wasenderAccountIDs, tiktokshopAccountIDs, facebookPageIDs, instagramAccountIDs, telegramAccountIDs, wahaAccountIDs []string) ([]*Conversation, error) {
	conversations, err := s.repo.ListForAdmin(tenantID, lineAccountIDs, wasenderAccountIDs, tiktokshopAccountIDs, facebookPageIDs, instagramAccountIDs, telegramAccountIDs, wahaAccountIDs)
	if err != nil {
		return nil, err
	}

	// Fetch tags for all conversations
	if len(conversations) > 0 {
		ids := make([]string, len(conversations))
		for i, c := range conversations {
			ids[i] = c.ID
		}
		tagsMap, err := s.repo.GetTagsForConversations(ids)
		if err == nil {
			for _, c := range conversations {
				if tags, ok := tagsMap[c.ID]; ok {
					c.Tags = tags
				}
			}
		}
	}

	return conversations, nil
}

func (s *Service) GetByID(tenantID, id string) (*Conversation, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) UpdateStatus(tenantID, id, status string) (*Conversation, error) {
	conv, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, err
	}

	conv.Status = status
	conv.UpdatedAt = time.Now()

	if err := s.repo.UpdateStatus(id, status); err != nil {
		return nil, err
	}

	return conv, nil
}

func (s *Service) MarkAsRead(tenantID, id string) error {
	return s.repo.MarkAsRead(tenantID, id)
}

func (s *Service) UpdateCustomName(tenantID, id, customName string) error {
	return s.repo.UpdateCustomName(tenantID, id, customName)
}

func (s *Service) UpdateBotEnabled(tenantID, id string, enabled bool) error {
	return s.repo.UpdateBotEnabled(tenantID, id, enabled)
}

func (s *Service) GetBotEnabled(conversationID string) (bool, string, error) {
	return s.repo.GetBotEnabled(conversationID)
}
