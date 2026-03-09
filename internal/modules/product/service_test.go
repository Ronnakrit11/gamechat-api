package product

import (
	"errors"
	"testing"
)

type mockRepo struct {
	createFn  func(p *Product) error
	getByIDFn func(id string) (*Product, error)
	listFn    func(tenantID string) ([]*Product, error)
	updateFn  func(p *Product) error
	deleteFn  func(id string) error
}

func (m *mockRepo) Create(p *Product) error               { return m.createFn(p) }
func (m *mockRepo) GetByID(id string) (*Product, error)   { return m.getByIDFn(id) }
func (m *mockRepo) List(tenantID string) ([]*Product, error) { return m.listFn(tenantID) }
func (m *mockRepo) Update(p *Product) error               { return m.updateFn(p) }
func (m *mockRepo) Delete(id string) error                 { return m.deleteFn(id) }

var _ ProductRepository = (*mockRepo)(nil)

func TestService_Create_Success(t *testing.T) {
	repo := &mockRepo{createFn: func(p *Product) error { return nil }}
	svc := NewService(repo)
	if err := svc.Create(&Product{Name: "Widget"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Create_Error(t *testing.T) {
	repo := &mockRepo{createFn: func(p *Product) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.Create(&Product{Name: "Widget"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &Product{ID: "p1", Name: "Widget"}
	repo := &mockRepo{getByIDFn: func(id string) (*Product, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetByID("p1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected %s, got %s", want.ID, got.ID)
	}
}

func TestService_List_Success(t *testing.T) {
	products := []*Product{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listFn: func(tenantID string) ([]*Product, error) { return products, nil }}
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
	repo := &mockRepo{updateFn: func(p *Product) error { return nil }}
	svc := NewService(repo)
	if err := svc.Update(&Product{ID: "1"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Delete_Success(t *testing.T) {
	repo := &mockRepo{deleteFn: func(id string) error { return nil }}
	svc := NewService(repo)
	if err := svc.Delete("1"); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Delete_Error(t *testing.T) {
	repo := &mockRepo{deleteFn: func(id string) error { return errors.New("db error") }}
	svc := NewService(repo)
	if err := svc.Delete("1"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
