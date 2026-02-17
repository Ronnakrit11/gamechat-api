package adminstats

import (
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAdminStats(tenantID string, startDate, endDate time.Time) ([]*AdminStat, error) {
	return s.repo.GetAdminStats(tenantID, startDate, endDate)
}

func (s *Service) GetAdminDailyStats(tenantID string, startDate, endDate time.Time) ([]*AdminDailyStats, error) {
	return s.repo.GetAdminDailyStats(tenantID, startDate, endDate)
}

func (s *Service) GetAdminHourlyStats(tenantID string, startDate, endDate time.Time) ([]*AdminHourlyStats, error) {
	return s.repo.GetAdminHourlyStats(tenantID, startDate, endDate)
}
