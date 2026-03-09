package carcustomer

import (
	"errors"
	"testing"
)

type mockRepo struct {
	createFn  func(c *CarCustomer) error
	getByIDFn func(tenantID, id string) (*CarCustomer, error)
	listFn    func(tenantID string) ([]*CarCustomer, error)
	updateFn  func(c *CarCustomer) error
	deleteFn  func(tenantID, id string) error
}

func (m *mockRepo) Create(c *CarCustomer) error { return m.createFn(c) }
func (m *mockRepo) GetByID(tenantID, id string) (*CarCustomer, error) {
	return m.getByIDFn(tenantID, id)
}
func (m *mockRepo) List(tenantID string) ([]*CarCustomer, error) { return m.listFn(tenantID) }
func (m *mockRepo) Update(c *CarCustomer) error                  { return m.updateFn(c) }
func (m *mockRepo) Delete(tenantID, id string) error             { return m.deleteFn(tenantID, id) }

var _ CarCustomerRepository = (*mockRepo)(nil)

func TestService_Create_Success(t *testing.T) {
	repo := &mockRepo{createFn: func(c *CarCustomer) error { return nil }}
	svc := NewService(repo)
	if err := svc.Create(&CarCustomer{FirstName: "John"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Create_Error(t *testing.T) {
	repo := &mockRepo{createFn: func(c *CarCustomer) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.Create(&CarCustomer{FirstName: "John"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &CarCustomer{ID: "cc1", FirstName: "John"}
	repo := &mockRepo{getByIDFn: func(tenantID, id string) (*CarCustomer, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetByID("t1", "cc1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected %s, got %s", want.ID, got.ID)
	}
}

func TestService_List_Success(t *testing.T) {
	customers := []*CarCustomer{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listFn: func(tenantID string) ([]*CarCustomer, error) { return customers, nil }}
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
	repo := &mockRepo{updateFn: func(c *CarCustomer) error { return nil }}
	svc := NewService(repo)
	if err := svc.Update(&CarCustomer{ID: "1"}); err != nil {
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
