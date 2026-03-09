package medication

import (
	"errors"
	"testing"
)

type mockRepo struct {
	createMedicationFn        func(m *Medication) error
	getMedicationByIDFn       func(tenantID, id string) (*Medication, error)
	listMedicationsFn         func(tenantID string) ([]*Medication, error)
	listLowStockFn            func(tenantID string) ([]*Medication, error)
	updateMedicationFn        func(m *Medication) error
	deleteMedicationFn        func(tenantID, id string) error
	adjustStockFn             func(tenantID, id string, delta int) error
	createPrescriptionFn      func(p *Prescription) error
	getPrescriptionByIDFn     func(tenantID, id string) (*Prescription, error)
	listPrescriptionsByPatFn  func(tenantID, patientID string) ([]*Prescription, error)
	updatePrescriptionStatFn  func(tenantID, id, status string) error
	addPrescriptionItemFn     func(item *PrescriptionItem) error
	listPrescriptionItemsFn   func(prescriptionID string) ([]*PrescriptionItem, error)
	deletePrescriptionItemFn  func(id string) error
}

func (m *mockRepo) CreateMedication(med *Medication) error                          { return m.createMedicationFn(med) }
func (m *mockRepo) GetMedicationByID(tenantID, id string) (*Medication, error)      { return m.getMedicationByIDFn(tenantID, id) }
func (m *mockRepo) ListMedications(tenantID string) ([]*Medication, error)          { return m.listMedicationsFn(tenantID) }
func (m *mockRepo) ListLowStock(tenantID string) ([]*Medication, error)             { return m.listLowStockFn(tenantID) }
func (m *mockRepo) UpdateMedication(med *Medication) error                          { return m.updateMedicationFn(med) }
func (m *mockRepo) DeleteMedication(tenantID, id string) error                      { return m.deleteMedicationFn(tenantID, id) }
func (m *mockRepo) AdjustStock(tenantID, id string, delta int) error                { return m.adjustStockFn(tenantID, id, delta) }
func (m *mockRepo) CreatePrescription(p *Prescription) error                        { return m.createPrescriptionFn(p) }
func (m *mockRepo) GetPrescriptionByID(tenantID, id string) (*Prescription, error)  { return m.getPrescriptionByIDFn(tenantID, id) }
func (m *mockRepo) ListPrescriptionsByPatient(tenantID, patientID string) ([]*Prescription, error) { return m.listPrescriptionsByPatFn(tenantID, patientID) }
func (m *mockRepo) UpdatePrescriptionStatus(tenantID, id, status string) error      { return m.updatePrescriptionStatFn(tenantID, id, status) }
func (m *mockRepo) AddPrescriptionItem(item *PrescriptionItem) error                { return m.addPrescriptionItemFn(item) }
func (m *mockRepo) ListPrescriptionItems(prescriptionID string) ([]*PrescriptionItem, error) { return m.listPrescriptionItemsFn(prescriptionID) }
func (m *mockRepo) DeletePrescriptionItem(id string) error                          { return m.deletePrescriptionItemFn(id) }

var _ MedicationRepository = (*mockRepo)(nil)

func TestService_CreateMedication_Success(t *testing.T) {
	repo := &mockRepo{createMedicationFn: func(m *Medication) error { return nil }}
	svc := NewService(repo)
	if err := svc.CreateMedication(&Medication{Name: "Paracetamol"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_CreateMedication_Error(t *testing.T) {
	repo := &mockRepo{createMedicationFn: func(m *Medication) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.CreateMedication(&Medication{Name: "Paracetamol"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetMedicationByID_Success(t *testing.T) {
	want := &Medication{ID: "m1", Name: "Paracetamol"}
	repo := &mockRepo{getMedicationByIDFn: func(tenantID, id string) (*Medication, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetMedicationByID("t1", "m1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected %s, got %s", want.ID, got.ID)
	}
}

func TestService_ListMedications_Success(t *testing.T) {
	meds := []*Medication{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listMedicationsFn: func(tenantID string) ([]*Medication, error) { return meds, nil }}
	svc := NewService(repo)
	got, err := svc.ListMedications("t1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
}

func TestService_AdjustStock_Success(t *testing.T) {
	repo := &mockRepo{adjustStockFn: func(tenantID, id string, delta int) error { return nil }}
	svc := NewService(repo)
	if err := svc.AdjustStock("t1", "m1", -5); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_AdjustStock_Error(t *testing.T) {
	repo := &mockRepo{adjustStockFn: func(tenantID, id string, delta int) error { return errors.New("insufficient") }}
	svc := NewService(repo)
	if err := svc.AdjustStock("t1", "m1", -100); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_DispensePrescription_Success(t *testing.T) {
	pres := &Prescription{
		ID:     "rx1",
		Status: "pending",
		Items: []*PrescriptionItem{
			{MedicationID: "m1", Quantity: 2},
			{MedicationID: "m2", Quantity: 1},
		},
	}
	repo := &mockRepo{
		getPrescriptionByIDFn: func(tenantID, id string) (*Prescription, error) { return pres, nil },
		adjustStockFn:         func(tenantID, id string, delta int) error { return nil },
		updatePrescriptionStatFn: func(tenantID, id, status string) error {
			if status != "dispensed" {
				t.Fatalf("expected status dispensed, got %s", status)
			}
			return nil
		},
	}
	svc := NewService(repo)
	if err := svc.DispensePrescription("t1", "rx1"); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_DispensePrescription_StockError(t *testing.T) {
	pres := &Prescription{
		ID:    "rx1",
		Items: []*PrescriptionItem{{MedicationID: "m1", Quantity: 2}},
	}
	repo := &mockRepo{
		getPrescriptionByIDFn: func(tenantID, id string) (*Prescription, error) { return pres, nil },
		adjustStockFn:         func(tenantID, id string, delta int) error { return errors.New("insufficient stock") },
	}
	svc := NewService(repo)
	if err := svc.DispensePrescription("t1", "rx1"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
