package doctor

import (
	"errors"
	"testing"
)

// --- Mock Repository ---

type mockRepo struct {
	createFn  func(d *Doctor) error
	getByIDFn func(tenantID, id string) (*Doctor, error)
	listFn    func(tenantID string) ([]*Doctor, error)
	updateFn  func(d *Doctor) error
	deleteFn  func(tenantID, id string) error
}

func (m *mockRepo) Create(d *Doctor) error                       { return m.createFn(d) }
func (m *mockRepo) GetByID(tenantID, id string) (*Doctor, error) { return m.getByIDFn(tenantID, id) }
func (m *mockRepo) List(tenantID string) ([]*Doctor, error)      { return m.listFn(tenantID) }
func (m *mockRepo) Update(d *Doctor) error                       { return m.updateFn(d) }
func (m *mockRepo) Delete(tenantID, id string) error             { return m.deleteFn(tenantID, id) }

var _ DoctorRepository = (*mockRepo)(nil)

// --- Tests ---

func TestService_Create_Success(t *testing.T) {
	repo := &mockRepo{createFn: func(d *Doctor) error { return nil }}
	svc := NewService(repo)
	err := svc.Create(&Doctor{Name: "Dr. A"})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Create_Error(t *testing.T) {
	repo := &mockRepo{createFn: func(d *Doctor) error { return errors.New("db error") }}
	svc := NewService(repo)
	err := svc.Create(&Doctor{Name: "Dr. A"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// Verify wrapping preserves the original error
	if errors.Unwrap(err) == nil {
		t.Fatal("expected wrapped error, got unwrapped")
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &Doctor{ID: "1", Name: "Dr. A"}
	repo := &mockRepo{getByIDFn: func(tenantID, id string) (*Doctor, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetByID("t1", "1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected ID %s, got %s", want.ID, got.ID)
	}
}

func TestService_GetByID_NotFound(t *testing.T) {
	repo := &mockRepo{getByIDFn: func(tenantID, id string) (*Doctor, error) { return nil, errors.New("not found") }}
	svc := NewService(repo)
	_, err := svc.GetByID("t1", "999")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_List_Success(t *testing.T) {
	doctors := []*Doctor{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listFn: func(tenantID string) ([]*Doctor, error) { return doctors, nil }}
	svc := NewService(repo)
	got, err := svc.List("t1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 doctors, got %d", len(got))
	}
}

func TestService_Update_Success(t *testing.T) {
	repo := &mockRepo{updateFn: func(d *Doctor) error { return nil }}
	svc := NewService(repo)
	err := svc.Update(&Doctor{ID: "1", Name: "Dr. B"})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Delete_Success(t *testing.T) {
	repo := &mockRepo{deleteFn: func(tenantID, id string) error { return nil }}
	svc := NewService(repo)
	err := svc.Delete("t1", "1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Delete_Error(t *testing.T) {
	repo := &mockRepo{deleteFn: func(tenantID, id string) error { return errors.New("db error") }}
	svc := NewService(repo)
	err := svc.Delete("t1", "1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
