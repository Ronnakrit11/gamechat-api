package integration

import (
	"testing"
)

func TestService_IngestLabResult_MissingExternalID(t *testing.T) {
	svc := &Service{repo: nil}
	l := &LabResult{TestName: "CBC"}
	err := svc.IngestLabResult("tenant1", l)
	if err == nil {
		t.Fatal("expected error for missing externalId")
	}
}

func TestService_IngestLabResult_MissingTestName(t *testing.T) {
	svc := &Service{repo: nil}
	l := &LabResult{ExternalID: "ext-1"}
	err := svc.IngestLabResult("tenant1", l)
	if err == nil {
		t.Fatal("expected error for missing testName")
	}
}

func TestService_IngestPACSStudy_MissingExternalID(t *testing.T) {
	svc := &Service{repo: nil}
	s := &PACSStudy{StudyType: "xray"}
	err := svc.IngestPACSStudy("tenant1", s)
	if err == nil {
		t.Fatal("expected error for missing externalId")
	}
}

func TestService_IngestPACSStudy_MissingStudyInfo(t *testing.T) {
	svc := &Service{repo: nil}
	s := &PACSStudy{ExternalID: "ext-1"}
	err := svc.IngestPACSStudy("tenant1", s)
	if err == nil {
		t.Fatal("expected error for missing studyType/studyDescription")
	}
}

func TestParseTime_RFC3339(t *testing.T) {
	tm, err := parseTime("2025-01-15T10:30:00Z")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if tm.Year() != 2025 || tm.Month() != 1 || tm.Day() != 15 {
		t.Fatalf("unexpected date: %v", tm)
	}
}

func TestParseTime_DateOnly(t *testing.T) {
	tm, err := parseTime("2025-06-01")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if tm.Year() != 2025 || tm.Month() != 6 {
		t.Fatalf("unexpected date: %v", tm)
	}
}

func TestParseTime_Invalid(t *testing.T) {
	_, err := parseTime("not-a-date")
	if err == nil {
		t.Fatal("expected error for invalid date")
	}
}

func TestService_IngestLabResultBatch_Validation(t *testing.T) {
	svc := &Service{repo: nil}
	results := []*LabResult{
		{ExternalID: "", TestName: "CBC"},   // missing externalId
		{ExternalID: "x1", TestName: ""},    // missing testName
	}
	success, errors, _ := svc.IngestLabResultBatch("tenant1", results)
	if success != 0 {
		t.Fatalf("expected 0 success, got %d", success)
	}
	if len(errors) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(errors))
	}
}
