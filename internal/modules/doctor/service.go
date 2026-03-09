package doctor

import "fmt"

// DoctorRepository defines the data access interface for the doctor module.
type DoctorRepository interface {
	Create(d *Doctor) error
	GetByID(tenantID, id string) (*Doctor, error)
	List(tenantID string) ([]*Doctor, error)
	Update(d *Doctor) error
	Delete(tenantID, id string) error
}

type Service struct {
	repo DoctorRepository
}

func NewService(repo DoctorRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(d *Doctor) error {
	if err := s.repo.Create(d); err != nil {
		return fmt.Errorf("create doctor: %w", err)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*Doctor, error) {
	d, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get doctor %s: %w", id, err)
	}
	return d, nil
}

func (s *Service) List(tenantID string) ([]*Doctor, error) {
	doctors, err := s.repo.List(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list doctors: %w", err)
	}
	return doctors, nil
}

func (s *Service) Update(d *Doctor) error {
	if err := s.repo.Update(d); err != nil {
		return fmt.Errorf("update doctor %s: %w", d.ID, err)
	}
	return nil
}

func (s *Service) Delete(tenantID, id string) error {
	if err := s.repo.Delete(tenantID, id); err != nil {
		return fmt.Errorf("delete doctor %s: %w", id, err)
	}
	return nil
}
