package car

import "fmt"

// CarRepository defines the data access interface for the car module.
type CarRepository interface {
	Create(c *Car) error
	GetByID(tenantID, id string) (*Car, error)
	List(tenantID, status, brand string) ([]*Car, error)
	Update(c *Car) error
	Delete(tenantID, id string) error
	UpdateStatus(tenantID, id, status string) error
}

type Service struct {
	repo CarRepository
}

func NewService(repo CarRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(c *Car) error {
	if err := s.repo.Create(c); err != nil {
		return fmt.Errorf("create car: %w", err)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*Car, error) {
	c, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get car %s: %w", id, err)
	}
	return c, nil
}

func (s *Service) List(tenantID, status, brand string) ([]*Car, error) {
	cars, err := s.repo.List(tenantID, status, brand)
	if err != nil {
		return nil, fmt.Errorf("list cars: %w", err)
	}
	return cars, nil
}

func (s *Service) Update(c *Car) error {
	if err := s.repo.Update(c); err != nil {
		return fmt.Errorf("update car %s: %w", c.ID, err)
	}
	return nil
}

func (s *Service) Delete(tenantID, id string) error {
	if err := s.repo.Delete(tenantID, id); err != nil {
		return fmt.Errorf("delete car %s: %w", id, err)
	}
	return nil
}

func (s *Service) UpdateStatus(tenantID, id, status string) error {
	if err := s.repo.UpdateStatus(tenantID, id, status); err != nil {
		return fmt.Errorf("update car status %s: %w", id, err)
	}
	return nil
}
