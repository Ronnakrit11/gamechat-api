package knowledge

import (
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(tenantID string) ([]*KnowledgeItem, error) {
	return s.repo.List(tenantID)
}

func (s *Service) GetByID(tenantID, id string) (*KnowledgeItem, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) Create(item *KnowledgeItem) error {
	return s.repo.Create(item)
}

func (s *Service) Update(item *KnowledgeItem) error {
	return s.repo.Update(item)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

// MatchKeyword searches active knowledge items for a keyword match against the customer message.
// Returns the first matching KnowledgeItem or nil if no match found.
// ListActiveForChannel returns active knowledge items for a specific channel + global items.
func (s *Service) ListActiveForChannel(tenantID, channelType, channelID string) ([]*KnowledgeItem, error) {
	items, err := s.repo.ListActive(tenantID)
	if err != nil {
		return nil, err
	}

	var filtered []*KnowledgeItem
	for _, item := range items {
		// Include global items (no channel) and channel-specific items
		if item.ChannelID == "" || (item.ChannelType == channelType && item.ChannelID == channelID) {
			filtered = append(filtered, item)
		}
	}

	return filtered, nil
}

func (s *Service) MatchKeyword(tenantID, customerMessage string) (*KnowledgeItem, error) {
	return s.MatchKeywordForChannel(tenantID, customerMessage, "", "")
}

// MatchKeywordForChannel searches active knowledge items filtered by channel.
// Items with empty channelID match all channels (global knowledge).
// Items with a specific channelID only match that channel.
func (s *Service) MatchKeywordForChannel(tenantID, customerMessage, channelType, channelID string) (*KnowledgeItem, error) {
	items, err := s.repo.ListActive(tenantID)
	if err != nil {
		return nil, err
	}

	msgLower := strings.ToLower(strings.TrimSpace(customerMessage))
	if msgLower == "" {
		return nil, nil
	}

	for _, item := range items {
		// Filter by channel: match if item has no channel (global) or matches the specific channel
		if item.ChannelID != "" && (item.ChannelType != channelType || item.ChannelID != channelID) {
			continue
		}

		for _, keyword := range item.Keywords {
			kwLower := strings.ToLower(strings.TrimSpace(keyword))
			if kwLower == "" {
				continue
			}
			if strings.Contains(msgLower, kwLower) {
				return item, nil
			}
		}
	}

	return nil, nil
}
