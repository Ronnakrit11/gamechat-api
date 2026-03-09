package clinic

import (
	"errors"
	"testing"
)

type mockRepo struct {
	createFn        func(c *Clinic) error
	getByIDFn       func(tenantID, id string) (*Clinic, error)
	listFn          func(tenantID string) ([]*Clinic, error)
	updateFn        func(c *Clinic) error
	deleteFn        func(tenantID, id string) error
	addDoctorFn     func(clinicID, doctorID string) error
	removeDoctorFn  func(clinicID, doctorID string) error
	listDoctorIDsFn func(clinicID string) ([]string, error)
	addPatientFn    func(clinicID, patientID string) error
	removePatientFn func(clinicID, patientID string) error
	listPatientIDsFn func(clinicID string) ([]string, error)
}

func (m *mockRepo) Create(c *Clinic) error                          { return m.createFn(c) }
func (m *mockRepo) GetByID(tenantID, id string) (*Clinic, error)    { return m.getByIDFn(tenantID, id) }
func (m *mockRepo) List(tenantID string) ([]*Clinic, error)         { return m.listFn(tenantID) }
func (m *mockRepo) Update(c *Clinic) error                          { return m.updateFn(c) }
func (m *mockRepo) Delete(tenantID, id string) error                { return m.deleteFn(tenantID, id) }
func (m *mockRepo) AddDoctor(clinicID, doctorID string) error       { return m.addDoctorFn(clinicID, doctorID) }
func (m *mockRepo) RemoveDoctor(clinicID, doctorID string) error    { return m.removeDoctorFn(clinicID, doctorID) }
func (m *mockRepo) ListDoctorIDs(clinicID string) ([]string, error) { return m.listDoctorIDsFn(clinicID) }
func (m *mockRepo) AddPatient(clinicID, patientID string) error     { return m.addPatientFn(clinicID, patientID) }
func (m *mockRepo) RemovePatient(clinicID, patientID string) error  { return m.removePatientFn(clinicID, patientID) }
func (m *mockRepo) ListPatientIDs(clinicID string) ([]string, error) { return m.listPatientIDsFn(clinicID) }

var _ ClinicRepository = (*mockRepo)(nil)

func TestService_Create_Success(t *testing.T) {
	repo := &mockRepo{createFn: func(c *Clinic) error { return nil }}
	svc := NewService(repo)
	if err := svc.Create(&Clinic{Name: "Clinic A"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Create_Error(t *testing.T) {
	repo := &mockRepo{createFn: func(c *Clinic) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.Create(&Clinic{Name: "Clinic A"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &Clinic{ID: "c1", Name: "Clinic A"}
	repo := &mockRepo{getByIDFn: func(tenantID, id string) (*Clinic, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetByID("t1", "c1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected ID %s, got %s", want.ID, got.ID)
	}
}

func TestService_List_Success(t *testing.T) {
	clinics := []*Clinic{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listFn: func(tenantID string) ([]*Clinic, error) { return clinics, nil }}
	svc := NewService(repo)
	got, err := svc.List("t1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
}

func TestService_Update_Success(t *testing.T) {
	repo := &mockRepo{updateFn: func(c *Clinic) error { return nil }}
	svc := NewService(repo)
	if err := svc.Update(&Clinic{ID: "1"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Delete_Success(t *testing.T) {
	repo := &mockRepo{deleteFn: func(tenantID, id string) error { return nil }}
	svc := NewService(repo)
	if err := svc.Delete("t1", "1"); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_AddDoctor_Success(t *testing.T) {
	repo := &mockRepo{addDoctorFn: func(clinicID, doctorID string) error { return nil }}
	svc := NewService(repo)
	if err := svc.AddDoctor("c1", "d1"); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_ListDoctorIDs_Success(t *testing.T) {
	repo := &mockRepo{listDoctorIDsFn: func(clinicID string) ([]string, error) { return []string{"d1", "d2"}, nil }}
	svc := NewService(repo)
	ids, err := svc.ListDoctorIDs("c1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2, got %d", len(ids))
	}
}
