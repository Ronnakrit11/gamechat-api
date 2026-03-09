package patient

import "fmt"

// PatientRepository defines the data access interface for the patient module.
type PatientRepository interface {
	Create(p *Patient) error
	GetByID(tenantID, id string) (*Patient, error)
	List(tenantID string) ([]*Patient, error)
	Search(tenantID, keyword string) ([]*Patient, error)
	Update(p *Patient) error
	Delete(tenantID, id string) error
	LinkConversation(patientID, conversationID string) error
	UnlinkConversation(patientID, conversationID string) error
	GetByConversation(conversationID string) (*Patient, error)
}

type Service struct {
	repo PatientRepository
}

func NewService(repo PatientRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(p *Patient) error {
	if err := s.repo.Create(p); err != nil {
		return fmt.Errorf("create patient: %w", err)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*Patient, error) {
	p, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get patient %s: %w", id, err)
	}
	return p, nil
}

func (s *Service) List(tenantID string) ([]*Patient, error) {
	patients, err := s.repo.List(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list patients: %w", err)
	}
	return patients, nil
}

func (s *Service) Search(tenantID, keyword string) ([]*Patient, error) {
	patients, err := s.repo.Search(tenantID, keyword)
	if err != nil {
		return nil, fmt.Errorf("search patients: %w", err)
	}
	return patients, nil
}

func (s *Service) Update(p *Patient) error {
	if err := s.repo.Update(p); err != nil {
		return fmt.Errorf("update patient %s: %w", p.ID, err)
	}
	return nil
}

func (s *Service) Delete(tenantID, id string) error {
	if err := s.repo.Delete(tenantID, id); err != nil {
		return fmt.Errorf("delete patient %s: %w", id, err)
	}
	return nil
}

func (s *Service) LinkConversation(patientID, conversationID string) error {
	return s.repo.LinkConversation(patientID, conversationID)
}

func (s *Service) UnlinkConversation(patientID, conversationID string) error {
	return s.repo.UnlinkConversation(patientID, conversationID)
}

func (s *Service) GetByConversation(conversationID string) (*Patient, error) {
	return s.repo.GetByConversation(conversationID)
}
