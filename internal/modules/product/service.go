package product

import "fmt"

// ProductRepository defines the data access interface for the product module.
type ProductRepository interface {
	Create(p *Product) error
	GetByID(id string) (*Product, error)
	List(tenantID string) ([]*Product, error)
	Update(p *Product) error
	Delete(id string) error
}

type Service struct {
	repo ProductRepository
}

func NewService(repo ProductRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(p *Product) error {
	if err := s.repo.Create(p); err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

func (s *Service) GetByID(id string) (*Product, error) {
	p, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("get product %s: %w", id, err)
	}
	return p, nil
}

func (s *Service) List(tenantID string) ([]*Product, error) {
	products, err := s.repo.List(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	return products, nil
}

func (s *Service) Update(p *Product) error {
	if err := s.repo.Update(p); err != nil {
		return fmt.Errorf("update product %s: %w", p.ID, err)
	}
	return nil
}

func (s *Service) Delete(id string) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("delete product %s: %w", id, err)
	}
	return nil
}
