package carcustomer

import "fmt"

// CarCustomerRepository defines the data access interface for the car customer module.
type CarCustomerRepository interface {
	Create(c *CarCustomer) error
	GetByID(tenantID, id string) (*CarCustomer, error)
	List(tenantID string) ([]*CarCustomer, error)
	Update(c *CarCustomer) error
	Delete(tenantID, id string) error
}

type Service struct {
	repo CarCustomerRepository
}

func NewService(repo CarCustomerRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(c *CarCustomer) error {
	if err := s.repo.Create(c); err != nil {
		return fmt.Errorf("create car customer: %w", err)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*CarCustomer, error) {
	c, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get car customer %s: %w", id, err)
	}
	return c, nil
}

func (s *Service) List(tenantID string) ([]*CarCustomer, error) {
	customers, err := s.repo.List(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list car customers: %w", err)
	}
	return customers, nil
}

func (s *Service) Update(c *CarCustomer) error {
	if err := s.repo.Update(c); err != nil {
		return fmt.Errorf("update car customer %s: %w", c.ID, err)
	}
	return nil
}

func (s *Service) Delete(tenantID, id string) error {
	if err := s.repo.Delete(tenantID, id); err != nil {
		return fmt.Errorf("delete car customer %s: %w", id, err)
	}
	return nil
}
