package patient

import (
	"errors"
	"testing"
)

type mockRepo struct {
	createFn             func(p *Patient) error
	getByIDFn            func(tenantID, id string) (*Patient, error)
	listFn               func(tenantID string) ([]*Patient, error)
	searchFn             func(tenantID, keyword string) ([]*Patient, error)
	updateFn             func(p *Patient) error
	deleteFn             func(tenantID, id string) error
	linkConvFn           func(patientID, conversationID string) error
	unlinkConvFn         func(patientID, conversationID string) error
	getByConversationFn  func(conversationID string) (*Patient, error)
}

func (m *mockRepo) Create(p *Patient) error                              { return m.createFn(p) }
func (m *mockRepo) GetByID(tenantID, id string) (*Patient, error)        { return m.getByIDFn(tenantID, id) }
func (m *mockRepo) List(tenantID string) ([]*Patient, error)             { return m.listFn(tenantID) }
func (m *mockRepo) Search(tenantID, keyword string) ([]*Patient, error)  { return m.searchFn(tenantID, keyword) }
func (m *mockRepo) Update(p *Patient) error                              { return m.updateFn(p) }
func (m *mockRepo) Delete(tenantID, id string) error                     { return m.deleteFn(tenantID, id) }
func (m *mockRepo) LinkConversation(patientID, conversationID string) error   { return m.linkConvFn(patientID, conversationID) }
func (m *mockRepo) UnlinkConversation(patientID, conversationID string) error { return m.unlinkConvFn(patientID, conversationID) }
func (m *mockRepo) GetByConversation(conversationID string) (*Patient, error) { return m.getByConversationFn(conversationID) }

var _ PatientRepository = (*mockRepo)(nil)

func TestService_Create_Success(t *testing.T) {
	repo := &mockRepo{createFn: func(p *Patient) error { return nil }}
	svc := NewService(repo)
	if err := svc.Create(&Patient{FirstName: "John"}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestService_Create_Error(t *testing.T) {
	repo := &mockRepo{createFn: func(p *Patient) error { return errors.New("db error") }}
	svc := NewService(repo)
	err := svc.Create(&Patient{FirstName: "John"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &Patient{ID: "p1", FirstName: "John"}
	repo := &mockRepo{getByIDFn: func(tenantID, id string) (*Patient, error) { return want, nil }}
	svc := NewService(repo)
	got, err := svc.GetByID("t1", "p1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected ID %s, got %s", want.ID, got.ID)
	}
}

func TestService_List_Success(t *testing.T) {
	patients := []*Patient{{ID: "1"}, {ID: "2"}}
	repo := &mockRepo{listFn: func(tenantID string) ([]*Patient, error) { return patients, nil }}
	svc := NewService(repo)
	got, err := svc.List("t1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
}

func TestService_Search_Success(t *testing.T) {
	patients := []*Patient{{ID: "1", FirstName: "John"}}
	repo := &mockRepo{searchFn: func(tenantID, keyword string) ([]*Patient, error) { return patients, nil }}
	svc := NewService(repo)
	got, err := svc.Search("t1", "John")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
}

func TestService_Update_Success(t *testing.T) {
	repo := &mockRepo{updateFn: func(p *Patient) error { return nil }}
	svc := NewService(repo)
	if err := svc.Update(&Patient{ID: "1"}); err != nil {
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
