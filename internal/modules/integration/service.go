package integration

import (
	"database/sql"
	"fmt"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// ========== API Key ==========

func (s *Service) CreateAPIKey(tenantID, keyName string, scopes []string) (*APIKey, string, error) {
	plaintext, hash, prefix, err := GenerateAPIKey()
	if err != nil {
		return nil, "", fmt.Errorf("create api key: %w", err)
	}
	if len(scopes) == 0 {
		scopes = []string{"lis:write", "pacs:write"}
	}

	k := &APIKey{
		TenantID:   tenantID,
		KeyName:    keyName,
		APIKeyHash: hash,
		KeyPrefix:  prefix,
		Scopes:     scopes,
		IsActive:   true,
	}
	if err := s.repo.CreateAPIKey(k); err != nil {
		return nil, "", fmt.Errorf("save api key: %w", err)
	}
	return k, plaintext, nil
}

func (s *Service) ListAPIKeys(tenantID string) ([]*APIKey, error) {
	keys, err := s.repo.ListAPIKeys(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}
	return keys, nil
}

func (s *Service) DeleteAPIKey(tenantID, id string) error {
	if err := s.repo.DeleteAPIKey(tenantID, id); err != nil {
		return fmt.Errorf("delete api key: %w", err)
	}
	return nil
}

// ========== LIS ==========

func (s *Service) IngestLabResult(tenantID string, l *LabResult) error {
	l.TenantID = tenantID
	if l.ExternalID == "" {
		return fmt.Errorf("externalId is required")
	}
	if l.TestName == "" {
		return fmt.Errorf("testName is required")
	}
	if l.Status == "" {
		l.Status = "final"
	}
	if l.TestCategory == "" {
		l.TestCategory = "lab"
	}

	// Auto-match patient by HN
	if l.PatientHN != "" && l.PatientID == "" {
		if pid, err := s.repo.FindPatientIDByHN(tenantID, l.PatientHN); err == nil {
			l.PatientID = pid
		}
	}

	if err := s.repo.UpsertLabResult(l); err != nil {
		return fmt.Errorf("upsert lab result: %w", err)
	}
	return nil
}

func (s *Service) IngestLabResultBatch(tenantID string, results []*LabResult) (int, []string, error) {
	var errors []string
	success := 0
	for i, l := range results {
		if err := s.IngestLabResult(tenantID, l); err != nil {
			errors = append(errors, fmt.Sprintf("item[%d]: %v", i, err))
		} else {
			success++
		}
	}
	return success, errors, nil
}

func (s *Service) GetLabResult(tenantID, id string) (*LabResult, error) {
	l, err := s.repo.GetLabResult(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get lab result: %w", err)
	}
	return l, nil
}

func (s *Service) ListLabResults(tenantID string) ([]*LabResult, error) {
	results, err := s.repo.ListLabResults(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list lab results: %w", err)
	}
	return results, nil
}

func (s *Service) SyncLabToOPD(tenantID, labResultID string) error {
	l, err := s.repo.GetLabResult(tenantID, labResultID)
	if err != nil {
		return fmt.Errorf("get lab result for sync: %w", err)
	}
	if l.SyncedToOPD {
		return fmt.Errorf("lab result already synced to OPD")
	}
	if l.PatientID == "" {
		return fmt.Errorf("cannot sync: no patient matched (patientId is empty)")
	}

	// Try to find a visit
	visitID := l.VisitID
	if visitID == "" {
		if vid, err := s.repo.FindLatestVisitForPatient(tenantID, l.PatientID); err == nil {
			visitID = vid
		}
	}
	if visitID == "" {
		return fmt.Errorf("cannot sync: no open OPD visit found for patient")
	}

	var performedAt time.Time
	if l.PerformedAt != nil {
		performedAt = *l.PerformedAt
	}

	if _, err := s.repo.CreateOPDLabResult(
		tenantID, visitID, l.PatientID, l.TestName, l.TestCategory,
		l.ResultValue, l.NormalRange, l.ResultUnit, l.IsAbnormal, performedAt,
	); err != nil {
		return fmt.Errorf("create opd lab result: %w", err)
	}

	if err := s.repo.MarkLabSynced(l.ID); err != nil {
		return fmt.Errorf("mark lab synced: %w", err)
	}
	return nil
}

// ========== PACS ==========

func (s *Service) IngestPACSStudy(tenantID string, study *PACSStudy) error {
	study.TenantID = tenantID
	if study.ExternalID == "" {
		return fmt.Errorf("externalId is required")
	}
	if study.StudyType == "" && study.StudyDescription == "" {
		return fmt.Errorf("studyType or studyDescription is required")
	}
	if study.Status == "" {
		study.Status = "final"
	}
	if study.ImageURLs == nil {
		study.ImageURLs = []string{}
	}

	// Auto-match patient by HN
	if study.PatientHN != "" && study.PatientID == "" {
		if pid, err := s.repo.FindPatientIDByHN(tenantID, study.PatientHN); err == nil {
			study.PatientID = pid
		}
	}

	if err := s.repo.UpsertPACSStudy(study); err != nil {
		return fmt.Errorf("upsert pacs study: %w", err)
	}
	return nil
}

func (s *Service) GetPACSStudy(tenantID, id string) (*PACSStudy, error) {
	study, err := s.repo.GetPACSStudy(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get pacs study: %w", err)
	}
	return study, nil
}

func (s *Service) ListPACSStudies(tenantID string) ([]*PACSStudy, error) {
	studies, err := s.repo.ListPACSStudies(tenantID)
	if err != nil {
		return nil, fmt.Errorf("list pacs studies: %w", err)
	}
	return studies, nil
}

func (s *Service) SyncPACSToOPD(tenantID, studyID string) error {
	study, err := s.repo.GetPACSStudy(tenantID, studyID)
	if err != nil {
		return fmt.Errorf("get pacs study for sync: %w", err)
	}
	if study.SyncedToOPD {
		return fmt.Errorf("pacs study already synced to OPD")
	}
	if study.PatientID == "" {
		return fmt.Errorf("cannot sync: no patient matched (patientId is empty)")
	}

	visitID := study.VisitID
	if visitID == "" {
		if vid, err := s.repo.FindLatestVisitForPatient(tenantID, study.PatientID); err == nil && vid != "" {
			visitID = vid
		}
	}
	if visitID == "" {
		return fmt.Errorf("cannot sync: no open OPD visit found for patient")
	}

	var performedAt time.Time
	if study.PerformedAt != nil {
		performedAt = *study.PerformedAt
	}

	imageURL := ""
	if len(study.ImageURLs) > 0 {
		imageURL = study.ImageURLs[0]
	}

	if _, err := s.repo.CreateOPDLabResultFromPACS(
		tenantID, visitID, study.PatientID, study.StudyDescription,
		study.Findings, study.Impression, imageURL, performedAt,
	); err != nil {
		return fmt.Errorf("create opd lab result from pacs: %w", err)
	}

	if err := s.repo.MarkPACSSynced(study.ID); err != nil {
		return fmt.Errorf("mark pacs synced: %w", err)
	}
	return nil
}

// MatchPatientByHN attempts to find and set patientID for a given HN.
// Returns empty string and sql.ErrNoRows if not found.
func (s *Service) MatchPatientByHN(tenantID, hn string) (string, error) {
	pid, err := s.repo.FindPatientIDByHN(tenantID, hn)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("match patient: %w", err)
	}
	return pid, nil
}
