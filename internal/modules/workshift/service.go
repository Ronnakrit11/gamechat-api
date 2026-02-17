package workshift

import (
	"errors"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(tenantID, name, startTime, endTime string) (*WorkShift, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if startTime == "" || endTime == "" {
		return nil, errors.New("start time and end time are required")
	}

	shift := &WorkShift{
		TenantID:  tenantID,
		Name:      name,
		StartTime: startTime,
		EndTime:   endTime,
	}

	if err := s.repo.Create(shift); err != nil {
		return nil, errors.New("failed to create work shift")
	}

	return shift, nil
}

func (s *Service) List(tenantID string) ([]*WorkShift, error) {
	return s.repo.List(tenantID)
}

func (s *Service) GetByID(id string) (*WorkShift, error) {
	return s.repo.GetByID(id)
}

func (s *Service) Update(id, name, startTime, endTime string) (*WorkShift, error) {
	shift, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("work shift not found")
	}

	if name != "" {
		shift.Name = name
	}
	if startTime != "" {
		shift.StartTime = startTime
	}
	if endTime != "" {
		shift.EndTime = endTime
	}

	if err := s.repo.Update(shift); err != nil {
		return nil, errors.New("failed to update work shift")
	}

	return shift, nil
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
