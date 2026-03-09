package carpart

import "fmt"

// CarPartRepository defines the data access interface for the car part module.
type CarPartRepository interface {
	Create(p *CarPart) error
	GetByID(tenantID, id string) (*CarPart, error)
	List(tenantID string) ([]*CarPart, error)
	Update(p *CarPart) error
	Delete(tenantID, id string) error
	AdjustStock(tenantID, id string, qty float64) error
}

type Service struct {
	repo CarPartRepository
}

func NewService(repo CarPartRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(p *CarPart) error {
	if err := s.repo.Create(p); err != nil {
		return fmt.Errorf("create car part: %w", err)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*CarPart, error) {
	p, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get car part %s: %w", id, err)
	}
	return p, nil
}

func (s *Service) List(tenantID string) ([]*CarPart, error) {
	parts, err := s.repo.List(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list car parts: %w", err)
	}
	return parts, nil
}

func (s *Service) Update(p *CarPart) error {
	if err := s.repo.Update(p); err != nil {
		return fmt.Errorf("update car part %s: %w", p.ID, err)
	}
	return nil
}

func (s *Service) Delete(tenantID, id string) error {
	if err := s.repo.Delete(tenantID, id); err != nil {
		return fmt.Errorf("delete car part %s: %w", id, err)
	}
	return nil
}

func (s *Service) AdjustStock(tenantID, id string, qty float64) error {
	if err := s.repo.AdjustStock(tenantID, id, qty); err != nil {
		return fmt.Errorf("adjust car part stock %s: %w", id, err)
	}
	return nil
}
