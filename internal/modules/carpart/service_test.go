package carpart

import (
	"errors"
	"testing"
)

type mockRepo struct {
	createFn      func(p *CarPart) error
	getByIDFn     func(tenantID, id string) (*CarPart, error)
	listFn        func(tenantID string) ([]*CarPart, error)
	updateFn      func(p *CarPart) error
	deleteFn      func(tenantID, id string) error
	adjustStockFn func(tenantID, id string, qty float64) error
}

func (m *mockRepo) Create(p *CarPart) error                             { return m.createFn(p) }
func (m *mockRepo) GetByID(tenantID, id string) (*CarPart, error)       { return m.getByIDFn(tenantID, id) }
func (m *mockRepo) List(tenantID string) ([]*CarPart, error)            { return m.listFn(tenantID) }
func (m *mockRepo) Update(p *CarPart) error                             { return m.updateFn(p) }
func (m *mockRepo) Delete(tenantID, id string) error                    { return m.deleteFn(tenantID, id) }
func (m *mockRepo) AdjustStock(tenantID, id string, qty float64) error  { return m.adjustStockFn(tenantID, id, qty) }

var _ CarPartRepository = (*mockRepo)(nil)

func TestService_Create_Success(t *testing.T) {
	repo := &mockRepo{createFn: func(p *CarPart) error { return nil }}
	svc := NewService(repo)
	if err := svc.Create(&CarPart{Name: "Brake Pad"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Create_Error(t *testing.T) {
	repo := &mockRepo{createFn: func(p *CarPart) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.Create(&CarPart{Name: "Brake Pad"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &CarPart{ID: "p1", Name: "Brake Pad"}
	repo := &mockRepo{getByIDFn: func(tenantID, id string) (*CarPart, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetByID("t1", "p1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected %s, got %s", want.ID, got.ID)
	}
}

func TestService_List_Success(t *testing.T) {
	parts := []*CarPart{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listFn: func(tenantID string) ([]*CarPart, error) { return parts, nil }}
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
	repo := &mockRepo{updateFn: func(p *CarPart) error { return nil }}
	svc := NewService(repo)
	if err := svc.Update(&CarPart{ID: "1"}); err != nil {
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

func TestService_AdjustStock_Success(t *testing.T) {
	repo := &mockRepo{adjustStockFn: func(tenantID, id string, qty float64) error { return nil }}
	svc := NewService(repo)
	if err := svc.AdjustStock("t1", "p1", 10.0); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_AdjustStock_Error(t *testing.T) {
	repo := &mockRepo{adjustStockFn: func(tenantID, id string, qty float64) error { return errors.New("insufficient") }}
	svc := NewService(repo)
	if err := svc.AdjustStock("t1", "p1", -100); err == nil {
		t.Fatal("expected error, got nil")
	}
}
