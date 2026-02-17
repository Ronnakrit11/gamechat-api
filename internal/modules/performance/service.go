package performance

import (
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAdminPerformance(tenantID string, startDate, endDate time.Time) ([]*AdminPerformance, error) {
	return s.repo.GetAdminPerformance(tenantID, startDate, endDate)
}

func (s *Service) GetSlowResponses(tenantID string, startDate, endDate time.Time) ([]*SlowResponse, error) {
	return s.repo.GetSlowResponses(tenantID, startDate, endDate)
}

func (s *Service) GetPendingResponses(tenantID string) ([]*SlowResponse, error) {
	return s.repo.GetPendingResponses(tenantID)
}

func (s *Service) CreateWarning(adminID, tenantID, conversationID, warningType string) error {
	return s.repo.CreateWarning(adminID, tenantID, conversationID, warningType)
}

func (s *Service) CreateSlowResponseHistory(adminID, tenantID, conversationID, customerName, channelType string, customerMsgTime time.Time, adminResponseTime *time.Time, responseTimeSec int, wasWarned bool) error {
	return s.repo.CreateSlowResponseHistory(adminID, tenantID, conversationID, customerName, channelType, customerMsgTime, adminResponseTime, responseTimeSec, wasWarned)
}

func (s *Service) GetSlowResponseHistory(tenantID string, startDate, endDate time.Time, limit int) ([]*SlowResponseHistory, error) {
	return s.repo.GetSlowResponseHistory(tenantID, startDate, endDate, limit)
}
