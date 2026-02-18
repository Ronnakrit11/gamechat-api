package medication

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Medication
func (s *Service) CreateMedication(m *Medication) error {
	return s.repo.CreateMedication(m)
}

func (s *Service) GetMedicationByID(tenantID, id string) (*Medication, error) {
	return s.repo.GetMedicationByID(tenantID, id)
}

func (s *Service) ListMedications(tenantID string) ([]*Medication, error) {
	return s.repo.ListMedications(tenantID)
}

func (s *Service) ListLowStock(tenantID string) ([]*Medication, error) {
	return s.repo.ListLowStock(tenantID)
}

func (s *Service) UpdateMedication(m *Medication) error {
	return s.repo.UpdateMedication(m)
}

func (s *Service) DeleteMedication(tenantID, id string) error {
	return s.repo.DeleteMedication(tenantID, id)
}

func (s *Service) AdjustStock(tenantID, id string, delta int) error {
	return s.repo.AdjustStock(tenantID, id, delta)
}

// Prescription
func (s *Service) CreatePrescription(p *Prescription) error {
	return s.repo.CreatePrescription(p)
}

func (s *Service) GetPrescriptionByID(tenantID, id string) (*Prescription, error) {
	return s.repo.GetPrescriptionByID(tenantID, id)
}

func (s *Service) ListPrescriptionsByPatient(tenantID, patientID string) ([]*Prescription, error) {
	return s.repo.ListPrescriptionsByPatient(tenantID, patientID)
}

func (s *Service) UpdatePrescriptionStatus(tenantID, id, status string) error {
	return s.repo.UpdatePrescriptionStatus(tenantID, id, status)
}

func (s *Service) AddPrescriptionItem(item *PrescriptionItem) error {
	return s.repo.AddPrescriptionItem(item)
}

func (s *Service) ListPrescriptionItems(prescriptionID string) ([]*PrescriptionItem, error) {
	return s.repo.ListPrescriptionItems(prescriptionID)
}

func (s *Service) DeletePrescriptionItem(id string) error {
	return s.repo.DeletePrescriptionItem(id)
}

// Dispense: update status and deduct stock
func (s *Service) DispensePrescription(tenantID, prescriptionID string) error {
	pres, err := s.repo.GetPrescriptionByID(tenantID, prescriptionID)
	if err != nil {
		return err
	}

	for _, item := range pres.Items {
		if err := s.repo.AdjustStock(tenantID, item.MedicationID, -item.Quantity); err != nil {
			return err
		}
	}

	return s.repo.UpdatePrescriptionStatus(tenantID, prescriptionID, "dispensed")
}
