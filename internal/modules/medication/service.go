package medication

import "fmt"

// MedicationRepository defines the data access interface for the medication module.
type MedicationRepository interface {
	CreateMedication(m *Medication) error
	GetMedicationByID(tenantID, id string) (*Medication, error)
	ListMedications(tenantID string) ([]*Medication, error)
	ListLowStock(tenantID string) ([]*Medication, error)
	UpdateMedication(m *Medication) error
	DeleteMedication(tenantID, id string) error
	AdjustStock(tenantID, id string, delta int) error
	CreatePrescription(p *Prescription) error
	GetPrescriptionByID(tenantID, id string) (*Prescription, error)
	ListPrescriptionsByPatient(tenantID, patientID string) ([]*Prescription, error)
	UpdatePrescriptionStatus(tenantID, id, status string) error
	AddPrescriptionItem(item *PrescriptionItem) error
	ListPrescriptionItems(prescriptionID string) ([]*PrescriptionItem, error)
	DeletePrescriptionItem(id string) error
}

type Service struct {
	repo MedicationRepository
}

func NewService(repo MedicationRepository) *Service {
	return &Service{repo: repo}
}

// Medication
func (s *Service) CreateMedication(m *Medication) error {
	if err := s.repo.CreateMedication(m); err != nil {
		return fmt.Errorf("create medication: %w", err)
	}
	return nil
}

func (s *Service) GetMedicationByID(tenantID, id string) (*Medication, error) {
	m, err := s.repo.GetMedicationByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get medication %s: %w", id, err)
	}
	return m, nil
}

func (s *Service) ListMedications(tenantID string) ([]*Medication, error) {
	meds, err := s.repo.ListMedications(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list medications: %w", err)
	}
	return meds, nil
}

func (s *Service) ListLowStock(tenantID string) ([]*Medication, error) {
	meds, err := s.repo.ListLowStock(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list low stock medications: %w", err)
	}
	return meds, nil
}

func (s *Service) UpdateMedication(m *Medication) error {
	if err := s.repo.UpdateMedication(m); err != nil {
		return fmt.Errorf("update medication %s: %w", m.ID, err)
	}
	return nil
}

func (s *Service) DeleteMedication(tenantID, id string) error {
	if err := s.repo.DeleteMedication(tenantID, id); err != nil {
		return fmt.Errorf("delete medication %s: %w", id, err)
	}
	return nil
}

func (s *Service) AdjustStock(tenantID, id string, delta int) error {
	if err := s.repo.AdjustStock(tenantID, id, delta); err != nil {
		return fmt.Errorf("adjust medication stock %s: %w", id, err)
	}
	return nil
}

// Prescription
func (s *Service) CreatePrescription(p *Prescription) error {
	if err := s.repo.CreatePrescription(p); err != nil {
		return fmt.Errorf("create prescription: %w", err)
	}
	return nil
}

func (s *Service) GetPrescriptionByID(tenantID, id string) (*Prescription, error) {
	p, err := s.repo.GetPrescriptionByID(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get prescription %s: %w", id, err)
	}
	return p, nil
}

func (s *Service) ListPrescriptionsByPatient(tenantID, patientID string) ([]*Prescription, error) {
	list, err := s.repo.ListPrescriptionsByPatient(tenantID, patientID)
	if err != nil {
		return nil, fmt.Errorf("list prescriptions for patient %s: %w", patientID, err)
	}
	return list, nil
}

func (s *Service) UpdatePrescriptionStatus(tenantID, id, status string) error {
	if err := s.repo.UpdatePrescriptionStatus(tenantID, id, status); err != nil {
		return fmt.Errorf("update prescription status %s: %w", id, err)
	}
	return nil
}

func (s *Service) AddPrescriptionItem(item *PrescriptionItem) error {
	if err := s.repo.AddPrescriptionItem(item); err != nil {
		return fmt.Errorf("add prescription item: %w", err)
	}
	return nil
}

func (s *Service) ListPrescriptionItems(prescriptionID string) ([]*PrescriptionItem, error) {
	items, err := s.repo.ListPrescriptionItems(prescriptionID)
	if err != nil {
		return nil, fmt.Errorf("list prescription items %s: %w", prescriptionID, err)
	}
	return items, nil
}

func (s *Service) DeletePrescriptionItem(id string) error {
	if err := s.repo.DeletePrescriptionItem(id); err != nil {
		return fmt.Errorf("delete prescription item %s: %w", id, err)
	}
	return nil
}

// Dispense: update status and deduct stock
func (s *Service) DispensePrescription(tenantID, prescriptionID string) error {
	pres, err := s.repo.GetPrescriptionByID(tenantID, prescriptionID)
	if err != nil {
		return fmt.Errorf("get prescription for dispense %s: %w", prescriptionID, err)
	}

	for _, item := range pres.Items {
		if err := s.repo.AdjustStock(tenantID, item.MedicationID, -item.Quantity); err != nil {
			return fmt.Errorf("deduct stock for medication %s: %w", item.MedicationID, err)
		}
	}

	if err := s.repo.UpdatePrescriptionStatus(tenantID, prescriptionID, "dispensed"); err != nil {
		return fmt.Errorf("update prescription status to dispensed %s: %w", prescriptionID, err)
	}
	return nil
}
