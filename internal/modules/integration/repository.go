package integration

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// ========== API Key ==========

func (r *Repository) CreateAPIKey(k *APIKey) error {
	k.ID = uuid.New().String()
	k.CreatedAt = time.Now()
	k.UpdatedAt = time.Now()

	query := `
		INSERT INTO integration_api_keys (id, tenant_id, key_name, api_key_hash, key_prefix, scopes, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query,
		k.ID, k.TenantID, k.KeyName, k.APIKeyHash, k.KeyPrefix, pq.Array(k.Scopes), k.IsActive, k.CreatedAt, k.UpdatedAt,
	)
	return err
}

func (r *Repository) GetAPIKeyByPrefix(prefix string) (*APIKey, error) {
	query := `
		SELECT id, tenant_id, key_name, api_key_hash, key_prefix, scopes, is_active, last_used_at, created_at, updated_at
		FROM integration_api_keys
		WHERE key_prefix = $1 AND is_active = true
	`
	k := &APIKey{}
	err := r.db.DB.QueryRow(query, prefix).Scan(
		&k.ID, &k.TenantID, &k.KeyName, &k.APIKeyHash, &k.KeyPrefix, pq.Array(&k.Scopes), &k.IsActive, &k.LastUsedAt, &k.CreatedAt, &k.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return k, nil
}

func (r *Repository) ListAPIKeys(tenantID string) ([]*APIKey, error) {
	query := `
		SELECT id, tenant_id, key_name, key_prefix, scopes, is_active, last_used_at, created_at, updated_at
		FROM integration_api_keys
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []*APIKey
	for rows.Next() {
		k := &APIKey{}
		if err := rows.Scan(&k.ID, &k.TenantID, &k.KeyName, &k.KeyPrefix, pq.Array(&k.Scopes), &k.IsActive, &k.LastUsedAt, &k.CreatedAt, &k.UpdatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func (r *Repository) DeleteAPIKey(tenantID, id string) error {
	query := `DELETE FROM integration_api_keys WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) UpdateAPIKeyLastUsed(id string) error {
	query := `UPDATE integration_api_keys SET last_used_at = NOW() WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

// ========== LIS Lab Results ==========

func (r *Repository) UpsertLabResult(l *LabResult) error {
	l.UpdatedAt = time.Now()
	if l.ID == "" {
		l.ID = uuid.New().String()
		l.CreatedAt = time.Now()
	}

	rawData, _ := json.Marshal(l.RawData)
	if len(rawData) == 0 || string(rawData) == "null" {
		rawData = []byte("{}")
	}

	query := `
		INSERT INTO integration_lab_results (
			id, tenant_id, external_id, patient_hn, patient_id, visit_id, order_number, test_code,
			test_name, test_category, result_value, result_unit, normal_range, is_abnormal,
			status, performed_at, reported_by, raw_data, synced_to_opd, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		ON CONFLICT (tenant_id, external_id) DO UPDATE SET
			patient_hn = EXCLUDED.patient_hn,
			patient_id = EXCLUDED.patient_id,
			test_code = EXCLUDED.test_code,
			test_name = EXCLUDED.test_name,
			test_category = EXCLUDED.test_category,
			result_value = EXCLUDED.result_value,
			result_unit = EXCLUDED.result_unit,
			normal_range = EXCLUDED.normal_range,
			is_abnormal = EXCLUDED.is_abnormal,
			status = EXCLUDED.status,
			performed_at = EXCLUDED.performed_at,
			reported_by = EXCLUDED.reported_by,
			raw_data = EXCLUDED.raw_data,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	err := r.db.DB.QueryRow(query,
		l.ID, l.TenantID, l.ExternalID, l.PatientHN, l.PatientID, l.VisitID, l.OrderNumber, l.TestCode,
		l.TestName, l.TestCategory, l.ResultValue, l.ResultUnit, l.NormalRange, l.IsAbnormal,
		l.Status, l.PerformedAt, l.ReportedBy, rawData, l.SyncedToOPD, l.CreatedAt, l.UpdatedAt,
	).Scan(&l.ID, &l.CreatedAt, &l.UpdatedAt)
	return err
}

func (r *Repository) GetLabResult(tenantID, id string) (*LabResult, error) {
	query := `
		SELECT id, tenant_id, external_id, patient_hn, COALESCE(patient_id,''), COALESCE(visit_id,''),
			COALESCE(order_number,''), COALESCE(test_code,''), test_name, COALESCE(test_category,'lab'),
			COALESCE(result_value,''), COALESCE(result_unit,''), COALESCE(normal_range,''), is_abnormal,
			status, performed_at, COALESCE(reported_by,''), raw_data, synced_to_opd, created_at, updated_at
		FROM integration_lab_results
		WHERE id = $1 AND tenant_id = $2
	`
	l := &LabResult{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&l.ID, &l.TenantID, &l.ExternalID, &l.PatientHN, &l.PatientID, &l.VisitID,
		&l.OrderNumber, &l.TestCode, &l.TestName, &l.TestCategory,
		&l.ResultValue, &l.ResultUnit, &l.NormalRange, &l.IsAbnormal,
		&l.Status, &l.PerformedAt, &l.ReportedBy, &l.RawData, &l.SyncedToOPD, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return l, nil
}

func (r *Repository) ListLabResults(tenantID string) ([]*LabResult, error) {
	query := `
		SELECT id, tenant_id, external_id, patient_hn, COALESCE(patient_id,''), COALESCE(visit_id,''),
			COALESCE(order_number,''), COALESCE(test_code,''), test_name, COALESCE(test_category,'lab'),
			COALESCE(result_value,''), COALESCE(result_unit,''), COALESCE(normal_range,''), is_abnormal,
			status, performed_at, COALESCE(reported_by,''), raw_data, synced_to_opd, created_at, updated_at
		FROM integration_lab_results
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT 200
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*LabResult
	for rows.Next() {
		l := &LabResult{}
		if err := rows.Scan(
			&l.ID, &l.TenantID, &l.ExternalID, &l.PatientHN, &l.PatientID, &l.VisitID,
			&l.OrderNumber, &l.TestCode, &l.TestName, &l.TestCategory,
			&l.ResultValue, &l.ResultUnit, &l.NormalRange, &l.IsAbnormal,
			&l.Status, &l.PerformedAt, &l.ReportedBy, &l.RawData, &l.SyncedToOPD, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, l)
	}
	return results, nil
}

func (r *Repository) MarkLabSynced(id string) error {
	query := `UPDATE integration_lab_results SET synced_to_opd = true, updated_at = NOW() WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

// ========== PACS Studies ==========

func (r *Repository) UpsertPACSStudy(s *PACSStudy) error {
	s.UpdatedAt = time.Now()
	if s.ID == "" {
		s.ID = uuid.New().String()
		s.CreatedAt = time.Now()
	}

	rawData, _ := json.Marshal(s.RawData)
	if len(rawData) == 0 || string(rawData) == "null" {
		rawData = []byte("{}")
	}
	if s.ImageURLs == nil {
		s.ImageURLs = []string{}
	}

	query := `
		INSERT INTO integration_pacs_studies (
			id, tenant_id, external_id, patient_hn, patient_id, visit_id, accession_number,
			study_type, study_description, body_part, findings, impression, radiologist_name,
			performed_at, status, viewer_url, image_urls, raw_data, synced_to_opd, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		ON CONFLICT (tenant_id, external_id) DO UPDATE SET
			patient_hn = EXCLUDED.patient_hn,
			patient_id = EXCLUDED.patient_id,
			study_type = EXCLUDED.study_type,
			study_description = EXCLUDED.study_description,
			body_part = EXCLUDED.body_part,
			findings = EXCLUDED.findings,
			impression = EXCLUDED.impression,
			radiologist_name = EXCLUDED.radiologist_name,
			performed_at = EXCLUDED.performed_at,
			status = EXCLUDED.status,
			viewer_url = EXCLUDED.viewer_url,
			image_urls = EXCLUDED.image_urls,
			raw_data = EXCLUDED.raw_data,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	err := r.db.DB.QueryRow(query,
		s.ID, s.TenantID, s.ExternalID, s.PatientHN, s.PatientID, s.VisitID, s.AccessionNumber,
		s.StudyType, s.StudyDescription, s.BodyPart, s.Findings, s.Impression, s.RadiologistName,
		s.PerformedAt, s.Status, s.ViewerURL, pq.Array(s.ImageURLs), rawData, s.SyncedToOPD, s.CreatedAt, s.UpdatedAt,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	return err
}

func (r *Repository) GetPACSStudy(tenantID, id string) (*PACSStudy, error) {
	query := `
		SELECT id, tenant_id, external_id, patient_hn, COALESCE(patient_id,''), COALESCE(visit_id,''),
			COALESCE(accession_number,''), COALESCE(study_type,''), COALESCE(study_description,''),
			COALESCE(body_part,''), COALESCE(findings,''), COALESCE(impression,''),
			COALESCE(radiologist_name,''), performed_at, status, COALESCE(viewer_url,''),
			image_urls, raw_data, synced_to_opd, created_at, updated_at
		FROM integration_pacs_studies
		WHERE id = $1 AND tenant_id = $2
	`
	s := &PACSStudy{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&s.ID, &s.TenantID, &s.ExternalID, &s.PatientHN, &s.PatientID, &s.VisitID,
		&s.AccessionNumber, &s.StudyType, &s.StudyDescription,
		&s.BodyPart, &s.Findings, &s.Impression,
		&s.RadiologistName, &s.PerformedAt, &s.Status, &s.ViewerURL,
		pq.Array(&s.ImageURLs), &s.RawData, &s.SyncedToOPD, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *Repository) ListPACSStudies(tenantID string) ([]*PACSStudy, error) {
	query := `
		SELECT id, tenant_id, external_id, patient_hn, COALESCE(patient_id,''), COALESCE(visit_id,''),
			COALESCE(accession_number,''), COALESCE(study_type,''), COALESCE(study_description,''),
			COALESCE(body_part,''), COALESCE(findings,''), COALESCE(impression,''),
			COALESCE(radiologist_name,''), performed_at, status, COALESCE(viewer_url,''),
			image_urls, raw_data, synced_to_opd, created_at, updated_at
		FROM integration_pacs_studies
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT 200
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var studies []*PACSStudy
	for rows.Next() {
		s := &PACSStudy{}
		if err := rows.Scan(
			&s.ID, &s.TenantID, &s.ExternalID, &s.PatientHN, &s.PatientID, &s.VisitID,
			&s.AccessionNumber, &s.StudyType, &s.StudyDescription,
			&s.BodyPart, &s.Findings, &s.Impression,
			&s.RadiologistName, &s.PerformedAt, &s.Status, &s.ViewerURL,
			pq.Array(&s.ImageURLs), &s.RawData, &s.SyncedToOPD, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		studies = append(studies, s)
	}
	return studies, nil
}

func (r *Repository) MarkPACSSynced(id string) error {
	query := `UPDATE integration_pacs_studies SET synced_to_opd = true, updated_at = NOW() WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

// ========== Patient Matching ==========

func (r *Repository) FindPatientIDByHN(tenantID, hn string) (string, error) {
	query := `SELECT id FROM patients WHERE tenant_id = $1 AND hn_number = $2 LIMIT 1`
	var id string
	err := r.db.DB.QueryRow(query, tenantID, hn).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("patient not found for HN %s: %w", hn, err)
	}
	return id, nil
}

// CreateOPDLabResult inserts a row into the existing opd_lab_results table for sync.
func (r *Repository) CreateOPDLabResult(tenantID, visitID, patientID, testName, testCategory, result, normalRange, unit string, isAbnormal bool, testedAt time.Time) (string, error) {
	id := uuid.New().String()
	now := time.Now()
	if testedAt.IsZero() {
		testedAt = now
	}
	query := `
		INSERT INTO opd_lab_results (id, tenant_id, visit_id, patient_id, test_name, test_category,
			result, normal_range, unit, is_abnormal, image_url, notes, tested_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, '', 'Synced from LIS integration', $11, $12, $13)
	`
	_, err := r.db.DB.Exec(query, id, tenantID, visitID, patientID, testName, testCategory, result, normalRange, unit, isAbnormal, testedAt, now, now)
	if err != nil {
		return "", err
	}
	return id, nil
}

// CreateOPDLabResultFromPACS inserts a radiology result into opd_lab_results for sync.
func (r *Repository) CreateOPDLabResultFromPACS(tenantID, visitID, patientID, studyDesc, findings, impression string, imageURL string, performedAt time.Time) (string, error) {
	id := uuid.New().String()
	now := time.Now()
	if performedAt.IsZero() {
		performedAt = now
	}
	testName := studyDesc
	if testName == "" {
		testName = "Radiology Study"
	}
	result := findings
	if impression != "" {
		result = findings + "\n\nImpression: " + impression
	}
	query := `
		INSERT INTO opd_lab_results (id, tenant_id, visit_id, patient_id, test_name, test_category,
			result, normal_range, unit, is_abnormal, image_url, notes, tested_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'radiology', $6, '', '', false, $7, 'Synced from PACS integration', $8, $9, $10)
	`
	_, err := r.db.DB.Exec(query, id, tenantID, visitID, patientID, testName, result, imageURL, performedAt, now, now)
	if err != nil {
		return "", err
	}
	return id, nil
}

// FindLatestVisitForPatient finds the most recent open OPD visit for a patient.
func (r *Repository) FindLatestVisitForPatient(tenantID, patientID string) (string, error) {
	query := `
		SELECT id FROM opd_visits
		WHERE tenant_id = $1 AND patient_id = $2 AND status IN ('open','in_progress','waiting')
		ORDER BY created_at DESC LIMIT 1
	`
	var id string
	err := r.db.DB.QueryRow(query, tenantID, patientID).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}
