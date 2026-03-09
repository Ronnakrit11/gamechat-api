package clinicservice

import (
	"errors"
	"testing"
)

type mockRepo struct {
	createFn  func(cs *ClinicService) error
	getByIDFn func(tenantID, id string) (*ClinicService, error)
	listFn    func(tenantID string) ([]*ClinicService, error)
	updateFn  func(cs *ClinicService) error
	deleteFn  func(tenantID, id string) error
}

func (m *mockRepo) Create(cs *ClinicService) error                        { return m.createFn(cs) }
func (m *mockRepo) GetByID(tenantID, id string) (*ClinicService, error)   { return m.getByIDFn(tenantID, id) }
func (m *mockRepo) List(tenantID string) ([]*ClinicService, error)        { return m.listFn(tenantID) }
func (m *mockRepo) Update(cs *ClinicService) error                        { return m.updateFn(cs) }
func (m *mockRepo) Delete(tenantID, id string) error                      { return m.deleteFn(tenantID, id) }

var _ ClinicServiceRepository = (*mockRepo)(nil)

func TestService_Create_Success(t *testing.T) {
	repo := &mockRepo{createFn: func(cs *ClinicService) error { return nil }}
	svc := NewService(repo)
	if err := svc.Create(&ClinicService{Name: "Facial"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Create_Error(t *testing.T) {
	repo := &mockRepo{createFn: func(cs *ClinicService) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.Create(&ClinicService{Name: "Facial"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &ClinicService{ID: "s1", Name: "Facial"}
	repo := &mockRepo{getByIDFn: func(tenantID, id string) (*ClinicService, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetByID("t1", "s1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected %s, got %s", want.ID, got.ID)
	}
}

func TestService_List_Success(t *testing.T) {
	services := []*ClinicService{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listFn: func(tenantID string) ([]*ClinicService, error) { return services, nil }}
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
	repo := &mockRepo{updateFn: func(cs *ClinicService) error { return nil }}
	svc := NewService(repo)
	if err := svc.Update(&ClinicService{ID: "1"}); err != nil {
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

func TestService_Delete_Error(t *testing.T) {
	repo := &mockRepo{deleteFn: func(tenantID, id string) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.Delete("t1", "1"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
