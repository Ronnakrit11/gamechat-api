package clinic

import "fmt"

// ClinicRepository defines the data access interface for the clinic module.
type ClinicRepository interface {
	Create(c *Clinic) error
	GetByID(tenantID, id string) (*Clinic, error)
	List(tenantID string) ([]*Clinic, error)
	Update(c *Clinic) error
	Delete(tenantID, id string) error
	AddDoctor(clinicID, doctorID string) error
	RemoveDoctor(clinicID, doctorID string) error
	ListDoctorIDs(clinicID string) ([]string, error)
	AddPatient(clinicID, patientID string) error
	RemovePatient(clinicID, patientID string) error
	ListPatientIDs(clinicID string) ([]string, error)
}

type Service struct {
	repo ClinicRepository
}

func NewService(repo ClinicRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(c *Clinic) error {
	if err := s.repo.Create(c); err != nil {
		return fmt.Errorf("create clinic: %w", err)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*Clinic, error) {
	c, err := s.repo.GetByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get clinic %s: %w", id, err)
	}
	return c, nil
}

func (s *Service) List(tenantID string) ([]*Clinic, error) {
	clinics, err := s.repo.List(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list clinics: %w", err)
	}
	return clinics, nil
}

func (s *Service) Update(c *Clinic) error {
	if err := s.repo.Update(c); err != nil {
		return fmt.Errorf("update clinic %s: %w", c.ID, err)
	}
	return nil
}

func (s *Service) Delete(tenantID, id string) error {
	if err := s.repo.Delete(tenantID, id); err != nil {
		return fmt.Errorf("delete clinic %s: %w", id, err)
	}
	return nil
}

// Doctor junction
func (s *Service) AddDoctor(clinicID, doctorID string) error {
	if err := s.repo.AddDoctor(clinicID, doctorID); err != nil {
		return fmt.Errorf("add doctor to clinic %s: %w", clinicID, err)
	}
	return nil
}

func (s *Service) RemoveDoctor(clinicID, doctorID string) error {
	if err := s.repo.RemoveDoctor(clinicID, doctorID); err != nil {
		return fmt.Errorf("remove doctor from clinic %s: %w", clinicID, err)
	}
	return nil
}

func (s *Service) ListDoctorIDs(clinicID string) ([]string, error) {
	ids, err := s.repo.ListDoctorIDs(clinicID)
	if err != nil {
		return nil, fmt.Errorf("list clinic doctors %s: %w", clinicID, err)
	}
	return ids, nil
}

// Patient junction
func (s *Service) AddPatient(clinicID, patientID string) error {
	if err := s.repo.AddPatient(clinicID, patientID); err != nil {
		return fmt.Errorf("add patient to clinic %s: %w", clinicID, err)
	}
	return nil
}

func (s *Service) RemovePatient(clinicID, patientID string) error {
	if err := s.repo.RemovePatient(clinicID, patientID); err != nil {
		return fmt.Errorf("remove patient from clinic %s: %w", clinicID, err)
	}
	return nil
}

func (s *Service) ListPatientIDs(clinicID string) ([]string, error) {
	ids, err := s.repo.ListPatientIDs(clinicID)
	if err != nil {
		return nil, fmt.Errorf("list clinic patients %s: %w", clinicID, err)
	}
	return ids, nil
}
