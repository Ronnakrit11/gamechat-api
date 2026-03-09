package showroom

import "fmt"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(sh *Showroom) error {
	if err := s.repo.Create(sh); err != nil {
		return fmt.Errorf("create showroom: %w", err)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*Showroom, error) {
	sh, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get showroom %s: %w", id, err)
	}
	return sh, nil
}

func (s *Service) List(tenantID string) ([]*Showroom, error) {
	list, err := s.repo.List(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list showrooms: %w", err)
	}
	return list, nil
}

func (s *Service) Update(sh *Showroom) error {
	if err := s.repo.Update(sh); err != nil {
		return fmt.Errorf("update showroom %s: %w", sh.ID, err)
	}
	return nil
}

func (s *Service) Delete(tenantID, id string) error {
	if err := s.repo.Delete(tenantID, id); err != nil {
		return fmt.Errorf("delete showroom %s: %w", id, err)
	}
	return nil
}
