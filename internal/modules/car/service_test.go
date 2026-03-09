package car

import (
	"errors"
	"testing"
)

type mockRepo struct {
	createFn       func(c *Car) error
	getByIDFn      func(tenantID, id string) (*Car, error)
	listFn         func(tenantID, status, brand string) ([]*Car, error)
	updateFn       func(c *Car) error
	deleteFn       func(tenantID, id string) error
	updateStatusFn func(tenantID, id, status string) error
}

func (m *mockRepo) Create(c *Car) error                                  { return m.createFn(c) }
func (m *mockRepo) GetByID(tenantID, id string) (*Car, error)            { return m.getByIDFn(tenantID, id) }
func (m *mockRepo) List(tenantID, status, brand string) ([]*Car, error)  { return m.listFn(tenantID, status, brand) }
func (m *mockRepo) Update(c *Car) error                                  { return m.updateFn(c) }
func (m *mockRepo) Delete(tenantID, id string) error                     { return m.deleteFn(tenantID, id) }
func (m *mockRepo) UpdateStatus(tenantID, id, status string) error       { return m.updateStatusFn(tenantID, id, status) }

var _ CarRepository = (*mockRepo)(nil)

func TestService_Create_Success(t *testing.T) {
	repo := &mockRepo{createFn: func(c *Car) error { return nil }}
	svc := NewService(repo)
	if err := svc.Create(&Car{Brand: "Toyota"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Create_Error(t *testing.T) {
	repo := &mockRepo{createFn: func(c *Car) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.Create(&Car{Brand: "Toyota"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &Car{ID: "c1", Brand: "Toyota"}
	repo := &mockRepo{getByIDFn: func(tenantID, id string) (*Car, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetByID("t1", "c1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected %s, got %s", want.ID, got.ID)
	}
}

func TestService_List_Success(t *testing.T) {
	cars := []*Car{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listFn: func(tenantID, status, brand string) ([]*Car, error) { return cars, nil }}
	svc := NewService(repo)
	got, err := svc.List("t1", "", "")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
}

func TestService_Update_Success(t *testing.T) {
	repo := &mockRepo{updateFn: func(c *Car) error { return nil }}
	svc := NewService(repo)
	if err := svc.Update(&Car{ID: "1"}); err != nil {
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

func TestService_UpdateStatus_Success(t *testing.T) {
	repo := &mockRepo{updateStatusFn: func(tenantID, id, status string) error { return nil }}
	svc := NewService(repo)
	if err := svc.UpdateStatus("t1", "c1", "sold"); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_UpdateStatus_Error(t *testing.T) {
	repo := &mockRepo{updateStatusFn: func(tenantID, id, status string) error { return errors.New("invalid status") }}
	svc := NewService(repo)
	if err := svc.UpdateStatus("t1", "c1", "bad"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
