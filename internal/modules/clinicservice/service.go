package clinicservice

import "fmt"

// ClinicServiceRepository defines the data access interface for the clinic service module.
type ClinicServiceRepository interface {
	Create(cs *ClinicService) error
	GetByID(tenantID, id string) (*ClinicService, error)
	List(tenantID string) ([]*ClinicService, error)
	Update(cs *ClinicService) error
	Delete(tenantID, id string) error
}

type Service struct {
	repo ClinicServiceRepository
}

func NewService(repo ClinicServiceRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(cs *ClinicService) error {
	if err := s.repo.Create(cs); err != nil {
		return fmt.Errorf("create clinic service: %w", err)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*ClinicService, error) {
	cs, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get clinic service %s: %w", id, err)
	}
	return cs, nil
}

func (s *Service) List(tenantID string) ([]*ClinicService, error) {
	services, err := s.repo.List(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list clinic services: %w", err)
	}
	return services, nil
}

func (s *Service) Update(cs *ClinicService) error {
	if err := s.repo.Update(cs); err != nil {
		return fmt.Errorf("update clinic service %s: %w", cs.ID, err)
	}
	return nil
}

func (s *Service) Delete(tenantID, id string) error {
	if err := s.repo.Delete(tenantID, id); err != nil {
		return fmt.Errorf("delete clinic service %s: %w", id, err)
	}
	return nil
}
