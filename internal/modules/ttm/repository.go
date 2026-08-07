package ttm

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// ==================== TTM Records ====================

func (r *Repository) CreateRecord(rec *TTMRecord) error {
	rec.ID = uuid.New().String()
	rec.CreatedAt = time.Now()
	rec.UpdatedAt = time.Now()
	if rec.Status == "" {
		rec.Status = "in_progress"
	}
	if rec.TTMHistory == "" {
		rec.TTMHistory = "{}"
	}

	// Generate record number: TTM-YYYYMMDD-NNN
	dateStr := time.Now().Format("20060102")
	var count int
	r.db.DB.QueryRow(`SELECT COUNT(*)+1 FROM ttm_records WHERE tenant_id=$1`, rec.TenantID).Scan(&count)
	rec.RecordNumber = fmt.Sprintf("TTM-%s-%03d", dateStr, count)

	query := `
		INSERT INTO ttm_records (id, tenant_id, patient_id, record_number, visit_date, chief_complaint, present_illness,
			ttm_history, dominant_element, ttm_symptoms, diagnosis, disease_group,
			soap_subjective, soap_objective, soap_assessment, soap_plan, status, notes, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
	`
	_, err := r.db.DB.Exec(query,
		rec.ID, rec.TenantID, rec.PatientID, rec.RecordNumber, rec.VisitDate,
		rec.ChiefComplaint, rec.PresentIllness, rec.TTMHistory, rec.DominantElement, rec.TTMSymptoms,
		rec.Diagnosis, rec.DiseaseGroup,
		rec.SoapSubjective, rec.SoapObjective, rec.SoapAssessment, rec.SoapPlan,
		rec.Status, rec.Notes, rec.CreatedBy, rec.CreatedAt, rec.UpdatedAt,
	)
	return err
}

func (r *Repository) GetRecord(tenantID, id string) (*TTMRecord, error) {
	query := `
		SELECT t.id, t.tenant_id, t.patient_id, t.record_number, t.visit_date::text,
			COALESCE(t.chief_complaint,''), COALESCE(t.present_illness,''),
			COALESCE(t.ttm_history::text,'{}'), COALESCE(t.dominant_element,''), COALESCE(t.ttm_symptoms,''),
			COALESCE(t.diagnosis,''), COALESCE(t.disease_group,''),
			COALESCE(t.soap_subjective,''), COALESCE(t.soap_objective,''), COALESCE(t.soap_assessment,''), COALESCE(t.soap_plan,''),
			t.status, COALESCE(t.notes,''), COALESCE(t.created_by,''),
			COALESCE(p.first_name||' '||p.last_name,''),
			t.created_at, t.updated_at
		FROM ttm_records t
		LEFT JOIN patients p ON t.patient_id = p.id
		WHERE t.id=$1 AND t.tenant_id=$2
	`
	rec := &TTMRecord{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&rec.ID, &rec.TenantID, &rec.PatientID, &rec.RecordNumber, &rec.VisitDate,
		&rec.ChiefComplaint, &rec.PresentIllness, &rec.TTMHistory, &rec.DominantElement, &rec.TTMSymptoms,
		&rec.Diagnosis, &rec.DiseaseGroup,
		&rec.SoapSubjective, &rec.SoapObjective, &rec.SoapAssessment, &rec.SoapPlan,
		&rec.Status, &rec.Notes, &rec.CreatedBy, &rec.PatientName,
		&rec.CreatedAt, &rec.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	imgs, _ := r.ListRecordImages(rec.ID)
	rec.Images = imgs
	return rec, nil
}

func (r *Repository) ListRecords(tenantID, date, patientID string) ([]*TTMRecord, error) {
	query := `
		SELECT t.id, t.tenant_id, t.patient_id, t.record_number, t.visit_date::text,
			COALESCE(t.chief_complaint,''), COALESCE(t.present_illness,''),
			COALESCE(t.ttm_history::text,'{}'), COALESCE(t.dominant_element,''), COALESCE(t.ttm_symptoms,''),
			COALESCE(t.diagnosis,''), COALESCE(t.disease_group,''),
			COALESCE(t.soap_subjective,''), COALESCE(t.soap_objective,''), COALESCE(t.soap_assessment,''), COALESCE(t.soap_plan,''),
			t.status, COALESCE(t.notes,''), COALESCE(t.created_by,''),
			COALESCE(p.first_name||' '||p.last_name,''),
			t.created_at, t.updated_at
		FROM ttm_records t
		LEFT JOIN patients p ON t.patient_id = p.id
		WHERE t.tenant_id=$1
	`
	args := []interface{}{tenantID}
	idx := 2
	if date != "" {
		query += fmt.Sprintf(" AND t.visit_date=$%d::date", idx)
		args = append(args, date)
		idx++
	}
	if patientID != "" {
		query += fmt.Sprintf(" AND t.patient_id=$%d", idx)
		args = append(args, patientID)
		idx++
	}
	query += " ORDER BY t.created_at DESC LIMIT 500"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*TTMRecord
	for rows.Next() {
		rec := &TTMRecord{}
		if err := rows.Scan(
			&rec.ID, &rec.TenantID, &rec.PatientID, &rec.RecordNumber, &rec.VisitDate,
			&rec.ChiefComplaint, &rec.PresentIllness, &rec.TTMHistory, &rec.DominantElement, &rec.TTMSymptoms,
			&rec.Diagnosis, &rec.DiseaseGroup,
			&rec.SoapSubjective, &rec.SoapObjective, &rec.SoapAssessment, &rec.SoapPlan,
			&rec.Status, &rec.Notes, &rec.CreatedBy, &rec.PatientName,
			&rec.CreatedAt, &rec.UpdatedAt,
		); err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, nil
}

func (r *Repository) UpdateRecord(rec *TTMRecord) error {
	rec.UpdatedAt = time.Now()
	if rec.TTMHistory == "" {
		rec.TTMHistory = "{}"
	}
	query := `
		UPDATE ttm_records SET chief_complaint=$1, present_illness=$2, ttm_history=$3::jsonb, dominant_element=$4,
			ttm_symptoms=$5, diagnosis=$6, disease_group=$7,
			soap_subjective=$8, soap_objective=$9, soap_assessment=$10, soap_plan=$11,
			status=$12, notes=$13, updated_at=$14
		WHERE id=$15 AND tenant_id=$16
	`
	_, err := r.db.DB.Exec(query,
		rec.ChiefComplaint, rec.PresentIllness, rec.TTMHistory, rec.DominantElement,
		rec.TTMSymptoms, rec.Diagnosis, rec.DiseaseGroup,
		rec.SoapSubjective, rec.SoapObjective, rec.SoapAssessment, rec.SoapPlan,
		rec.Status, rec.Notes, rec.UpdatedAt, rec.ID, rec.TenantID,
	)
	return err
}

func (r *Repository) DeleteRecord(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_records WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// ---- Record Images ----

func (r *Repository) AddRecordImage(img *TTMRecordImage) error {
	img.ID = uuid.New().String()
	img.CreatedAt = time.Now()
	_, err := r.db.DB.Exec(`INSERT INTO ttm_record_images (id, record_id, image_url, caption, sort_order, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		img.ID, img.RecordID, img.ImageURL, img.Caption, img.SortOrder, img.CreatedAt)
	return err
}

func (r *Repository) ListRecordImages(recordID string) ([]TTMRecordImage, error) {
	rows, err := r.db.DB.Query(`SELECT id, record_id, image_url, COALESCE(caption,''), sort_order, created_at
		FROM ttm_record_images WHERE record_id=$1 ORDER BY sort_order, created_at`, recordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var imgs []TTMRecordImage
	for rows.Next() {
		img := TTMRecordImage{}
		if err := rows.Scan(&img.ID, &img.RecordID, &img.ImageURL, &img.Caption, &img.SortOrder, &img.CreatedAt); err != nil {
			return nil, err
		}
		imgs = append(imgs, img)
	}
	return imgs, nil
}

func (r *Repository) DeleteRecordImage(id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_record_images WHERE id=$1`, id)
	return err
}

// ==================== Treatment Types ====================

func (r *Repository) CreateTreatmentType(tt *TTMTreatmentType) error {
	tt.ID = uuid.New().String()
	tt.CreatedAt = time.Now()
	tt.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`INSERT INTO ttm_treatment_types (id, tenant_id, name, category, default_duration_min, price, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		tt.ID, tt.TenantID, tt.Name, tt.Category, tt.DefaultDurationMin, tt.Price, tt.IsActive, tt.CreatedAt, tt.UpdatedAt)
	return err
}

func (r *Repository) ListTreatmentTypes(tenantID string) ([]*TTMTreatmentType, error) {
	rows, err := r.db.DB.Query(`SELECT id, tenant_id, name, category, default_duration_min, price, is_active, created_at, updated_at
		FROM ttm_treatment_types WHERE tenant_id=$1 ORDER BY name`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMTreatmentType
	for rows.Next() {
		t := &TTMTreatmentType{}
		if err := rows.Scan(&t.ID, &t.TenantID, &t.Name, &t.Category, &t.DefaultDurationMin, &t.Price, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, nil
}

func (r *Repository) UpdateTreatmentType(tt *TTMTreatmentType) error {
	tt.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE ttm_treatment_types SET name=$1, category=$2, default_duration_min=$3, price=$4, is_active=$5, updated_at=$6
		WHERE id=$7 AND tenant_id=$8`,
		tt.Name, tt.Category, tt.DefaultDurationMin, tt.Price, tt.IsActive, tt.UpdatedAt, tt.ID, tt.TenantID)
	return err
}

func (r *Repository) DeleteTreatmentType(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_treatment_types WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// ==================== Treatments ====================

func (r *Repository) CreateTreatment(t *TTMTreatment) error {
	t.ID = uuid.New().String()
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
	if t.TreatedAt.IsZero() {
		t.TreatedAt = time.Now()
	}
	if t.Positions == "" {
		t.Positions = "[]"
	}
	query := `INSERT INTO ttm_treatments (id, tenant_id, record_id, patient_id, treatment_type_id, duration_min, positions, therapist_id, notes, treated_at, created_at, updated_at)
		VALUES ($1,$2,NULLIF($3,'')::uuid,$4,NULLIF($5,'')::uuid,$6,$7::jsonb,$8,$9,$10,$11,$12)`
	_, err := r.db.DB.Exec(query,
		t.ID, t.TenantID, t.RecordID, t.PatientID, t.TreatmentTypeID, t.DurationMin, t.Positions, t.TherapistID, t.Notes, t.TreatedAt, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *Repository) GetTreatment(tenantID, id string) (*TTMTreatment, error) {
	query := `SELECT t.id, t.tenant_id, COALESCE(t.record_id::text,''), t.patient_id, COALESCE(t.treatment_type_id::text,''),
		COALESCE(tt.name,''), t.duration_min, COALESCE(t.positions::text,'[]'), t.therapist_id, COALESCE(t.notes,''), t.treated_at,
		COALESCE(p.first_name||' '||p.last_name,''), t.created_at, t.updated_at
		FROM ttm_treatments t
		LEFT JOIN ttm_treatment_types tt ON t.treatment_type_id=tt.id
		LEFT JOIN patients p ON t.patient_id=p.id
		WHERE t.id=$1 AND t.tenant_id=$2`
	t := &TTMTreatment{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&t.ID, &t.TenantID, &t.RecordID, &t.PatientID, &t.TreatmentTypeID, &t.TreatmentName,
		&t.DurationMin, &t.Positions, &t.TherapistID, &t.Notes, &t.TreatedAt, &t.PatientName, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *Repository) ListTreatments(tenantID, patientID, recordID string) ([]*TTMTreatment, error) {
	query := `SELECT t.id, t.tenant_id, COALESCE(t.record_id::text,''), t.patient_id, COALESCE(t.treatment_type_id::text,''),
		COALESCE(tt.name,''), t.duration_min, COALESCE(t.positions::text,'[]'), t.therapist_id, COALESCE(t.notes,''), t.treated_at,
		COALESCE(p.first_name||' '||p.last_name,''), t.created_at, t.updated_at
		FROM ttm_treatments t
		LEFT JOIN ttm_treatment_types tt ON t.treatment_type_id=tt.id
		LEFT JOIN patients p ON t.patient_id=p.id
		WHERE t.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if patientID != "" {
		query += fmt.Sprintf(" AND t.patient_id=$%d", idx)
		args = append(args, patientID)
		idx++
	}
	if recordID != "" {
		query += fmt.Sprintf(" AND t.record_id=$%d::uuid", idx)
		args = append(args, recordID)
		idx++
	}
	query += " ORDER BY t.treated_at DESC LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMTreatment
	for rows.Next() {
		t := &TTMTreatment{}
		if err := rows.Scan(&t.ID, &t.TenantID, &t.RecordID, &t.PatientID, &t.TreatmentTypeID, &t.TreatmentName,
			&t.DurationMin, &t.Positions, &t.TherapistID, &t.Notes, &t.TreatedAt, &t.PatientName, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, nil
}

func (r *Repository) UpdateTreatment(t *TTMTreatment) error {
	t.UpdatedAt = time.Now()
	if t.Positions == "" {
		t.Positions = "[]"
	}
	_, err := r.db.DB.Exec(`UPDATE ttm_treatments SET treatment_type_id=NULLIF($1,'')::uuid, duration_min=$2, positions=$3::jsonb, therapist_id=$4, notes=$5, updated_at=$6
		WHERE id=$7 AND tenant_id=$8`,
		t.TreatmentTypeID, t.DurationMin, t.Positions, t.TherapistID, t.Notes, t.UpdatedAt, t.ID, t.TenantID)
	return err
}

func (r *Repository) DeleteTreatment(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_treatments WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// ==================== Herbs ====================

func (r *Repository) CreateHerb(h *TTMHerb) error {
	h.ID = uuid.New().String()
	h.CreatedAt = time.Now()
	h.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`INSERT INTO ttm_herbs (id, tenant_id, name, thai_name, properties, unit, stock, min_stock, expiry_date, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		h.ID, h.TenantID, h.Name, h.ThaiName, h.Properties, h.Unit, h.Stock, h.MinStock, h.ExpiryDate, h.IsActive, h.CreatedAt, h.UpdatedAt)
	return err
}

func (r *Repository) ListHerbs(tenantID string) ([]*TTMHerb, error) {
	rows, err := r.db.DB.Query(`SELECT id, tenant_id, name, COALESCE(thai_name,''), COALESCE(properties,''), COALESCE(unit,''),
		stock, min_stock, expiry_date, is_active, created_at, updated_at
		FROM ttm_herbs WHERE tenant_id=$1 ORDER BY name`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMHerb
	for rows.Next() {
		h := &TTMHerb{}
		if err := rows.Scan(&h.ID, &h.TenantID, &h.Name, &h.ThaiName, &h.Properties, &h.Unit, &h.Stock, &h.MinStock, &h.ExpiryDate, &h.IsActive, &h.CreatedAt, &h.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, nil
}

func (r *Repository) UpdateHerb(h *TTMHerb) error {
	h.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE ttm_herbs SET name=$1, thai_name=$2, properties=$3, unit=$4, stock=$5, min_stock=$6, expiry_date=$7, is_active=$8, updated_at=$9
		WHERE id=$10 AND tenant_id=$11`,
		h.Name, h.ThaiName, h.Properties, h.Unit, h.Stock, h.MinStock, h.ExpiryDate, h.IsActive, h.UpdatedAt, h.ID, h.TenantID)
	return err
}

func (r *Repository) DeleteHerb(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_herbs WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

func (r *Repository) ListLowStockHerbs(tenantID string) ([]*TTMHerb, error) {
	rows, err := r.db.DB.Query(`SELECT id, tenant_id, name, COALESCE(thai_name,''), COALESCE(properties,''), COALESCE(unit,''),
		stock, min_stock, expiry_date, is_active, created_at, updated_at
		FROM ttm_herbs WHERE tenant_id=$1 AND stock <= min_stock AND is_active=true ORDER BY stock ASC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMHerb
	for rows.Next() {
		h := &TTMHerb{}
		if err := rows.Scan(&h.ID, &h.TenantID, &h.Name, &h.ThaiName, &h.Properties, &h.Unit, &h.Stock, &h.MinStock, &h.ExpiryDate, &h.IsActive, &h.CreatedAt, &h.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, nil
}

func (r *Repository) ListExpiringHerbs(tenantID string, withinDays int) ([]*TTMHerb, error) {
	rows, err := r.db.DB.Query(`SELECT id, tenant_id, name, COALESCE(thai_name,''), COALESCE(properties,''), COALESCE(unit,''),
		stock, min_stock, expiry_date, is_active, created_at, updated_at
		FROM ttm_herbs WHERE tenant_id=$1 AND expiry_date IS NOT NULL AND expiry_date <= CURRENT_DATE + $2::int
		ORDER BY expiry_date ASC`, tenantID, withinDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMHerb
	for rows.Next() {
		h := &TTMHerb{}
		if err := rows.Scan(&h.ID, &h.TenantID, &h.Name, &h.ThaiName, &h.Properties, &h.Unit, &h.Stock, &h.MinStock, &h.ExpiryDate, &h.IsActive, &h.CreatedAt, &h.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, nil
}

func (r *Repository) AdjustHerbStock(tenantID, id string, delta int) error {
	_, err := r.db.DB.Exec(`UPDATE ttm_herbs SET stock=stock+$1, updated_at=$2 WHERE id=$3 AND tenant_id=$4`, delta, time.Now(), id, tenantID)
	return err
}

// ==================== Formulas ====================

func (r *Repository) CreateFormula(f *TTMFormula) error {
	f.ID = uuid.New().String()
	f.CreatedAt = time.Now()
	f.UpdatedAt = time.Now()
	f.IsActive = true
	_, err := r.db.DB.Exec(`INSERT INTO ttm_formulas (id, tenant_id, name, formula_type, indication, usage_instruction, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		f.ID, f.TenantID, f.Name, f.FormulaType, f.Indication, f.UsageInstruction, f.IsActive, f.CreatedAt, f.UpdatedAt)
	if err != nil {
		return err
	}
	for i := range f.Items {
		item := &f.Items[i]
		item.ID = uuid.New().String()
		item.FormulaID = f.ID
		r.db.DB.Exec(`INSERT INTO ttm_formula_items (id, formula_id, herb_id, amount, unit, created_at)
			VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6)`,
			item.ID, item.FormulaID, item.HerbID, item.Amount, item.Unit, time.Now())
	}
	return nil
}

func (r *Repository) GetFormula(tenantID, id string) (*TTMFormula, error) {
	f := &TTMFormula{}
	err := r.db.DB.QueryRow(`SELECT id, tenant_id, name, formula_type, COALESCE(indication,''), COALESCE(usage_instruction,''), is_active, created_at, updated_at
		FROM ttm_formulas WHERE id=$1 AND tenant_id=$2`, id, tenantID).Scan(
		&f.ID, &f.TenantID, &f.Name, &f.FormulaType, &f.Indication, &f.UsageInstruction, &f.IsActive, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	items, _ := r.ListFormulaItems(f.ID)
	f.Items = items
	return f, nil
}

func (r *Repository) ListFormulas(tenantID, formulaType string) ([]*TTMFormula, error) {
	query := `SELECT id, tenant_id, name, formula_type, COALESCE(indication,''), COALESCE(usage_instruction,''), is_active, created_at, updated_at
		FROM ttm_formulas WHERE tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if formulaType != "" {
		query += fmt.Sprintf(" AND formula_type=$%d", idx)
		args = append(args, formulaType)
		idx++
	}
	query += " ORDER BY name"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMFormula
	for rows.Next() {
		f := &TTMFormula{}
		if err := rows.Scan(&f.ID, &f.TenantID, &f.Name, &f.FormulaType, &f.Indication, &f.UsageInstruction, &f.IsActive, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		items, _ := r.ListFormulaItems(f.ID)
		f.Items = items
		list = append(list, f)
	}
	return list, nil
}

func (r *Repository) ListFormulaItems(formulaID string) ([]TTMFormulaItem, error) {
	rows, err := r.db.DB.Query(`SELECT fi.id, fi.formula_id, COALESCE(fi.herb_id::text,''), COALESCE(h.name,''), fi.amount, COALESCE(fi.unit,'')
		FROM ttm_formula_items fi LEFT JOIN ttm_herbs h ON fi.herb_id=h.id
		WHERE fi.formula_id=$1 ORDER BY fi.created_at`, formulaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []TTMFormulaItem
	for rows.Next() {
		item := TTMFormulaItem{}
		if err := rows.Scan(&item.ID, &item.FormulaID, &item.HerbID, &item.HerbName, &item.Amount, &item.Unit); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *Repository) UpdateFormula(f *TTMFormula) error {
	f.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE ttm_formulas SET name=$1, formula_type=$2, indication=$3, usage_instruction=$4, is_active=$5, updated_at=$6
		WHERE id=$7 AND tenant_id=$8`,
		f.Name, f.FormulaType, f.Indication, f.UsageInstruction, f.IsActive, f.UpdatedAt, f.ID, f.TenantID)
	if err != nil {
		return err
	}
	// Replace items
	r.db.DB.Exec(`DELETE FROM ttm_formula_items WHERE formula_id=$1`, f.ID)
	for i := range f.Items {
		item := &f.Items[i]
		item.ID = uuid.New().String()
		item.FormulaID = f.ID
		r.db.DB.Exec(`INSERT INTO ttm_formula_items (id, formula_id, herb_id, amount, unit, created_at)
			VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6)`,
			item.ID, item.FormulaID, item.HerbID, item.Amount, item.Unit, time.Now())
	}
	return nil
}

func (r *Repository) DeleteFormula(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_formulas WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// ==================== Prescriptions ====================

func (r *Repository) CreatePrescription(p *TTMPrescription) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	if p.Status == "" {
		p.Status = "pending"
	}
	_, err := r.db.DB.Exec(`INSERT INTO ttm_prescriptions (id, tenant_id, record_id, patient_id, doctor_id, status, notes, created_at, updated_at)
		VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9)`,
		p.ID, p.TenantID, p.RecordID, p.PatientID, p.DoctorID, p.Status, p.Notes, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}
	for i := range p.Items {
		item := &p.Items[i]
		item.ID = uuid.New().String()
		item.PrescriptionID = p.ID
		if item.AdjustedAmount == 0 {
			item.AdjustedAmount = item.Amount
		}
		r.db.DB.Exec(`INSERT INTO ttm_prescription_items (id, prescription_id, formula_id, formula_name, herb_id, herb_name, amount, adjusted_amount, unit, usage_instruction, created_at)
			VALUES ($1,$2,NULLIF($3,'')::uuid,$4,NULLIF($5,'')::uuid,$6,$7,$8,$9,$10,$11)`,
			item.ID, item.PrescriptionID, item.FormulaID, item.FormulaName, item.HerbID, item.HerbName, item.Amount, item.AdjustedAmount, item.Unit, item.UsageInstruction, time.Now())
	}
	return nil
}

func (r *Repository) GetPrescription(tenantID, id string) (*TTMPrescription, error) {
	p := &TTMPrescription{}
	err := r.db.DB.QueryRow(`SELECT pr.id, pr.tenant_id, COALESCE(pr.record_id::text,''), pr.patient_id, COALESCE(pr.doctor_id,''), pr.status, COALESCE(pr.notes,''),
		COALESCE(pt.first_name||' '||pt.last_name,''), pr.created_at, pr.updated_at
		FROM ttm_prescriptions pr LEFT JOIN patients pt ON pr.patient_id=pt.id
		WHERE pr.id=$1 AND pr.tenant_id=$2`, id, tenantID).Scan(
		&p.ID, &p.TenantID, &p.RecordID, &p.PatientID, &p.DoctorID, &p.Status, &p.Notes, &p.PatientName, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	items, _ := r.ListPrescriptionItems(p.ID)
	p.Items = items
	return p, nil
}

func (r *Repository) ListPrescriptions(tenantID, patientID string) ([]*TTMPrescription, error) {
	query := `SELECT pr.id, pr.tenant_id, COALESCE(pr.record_id::text,''), pr.patient_id, COALESCE(pr.doctor_id,''), pr.status, COALESCE(pr.notes,''),
		COALESCE(pt.first_name||' '||pt.last_name,''), pr.created_at, pr.updated_at
		FROM ttm_prescriptions pr LEFT JOIN patients pt ON pr.patient_id=pt.id
		WHERE pr.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if patientID != "" {
		query += fmt.Sprintf(" AND pr.patient_id=$%d", idx)
		args = append(args, patientID)
		idx++
	}
	query += " ORDER BY pr.created_at DESC LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMPrescription
	for rows.Next() {
		p := &TTMPrescription{}
		if err := rows.Scan(&p.ID, &p.TenantID, &p.RecordID, &p.PatientID, &p.DoctorID, &p.Status, &p.Notes, &p.PatientName, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func (r *Repository) ListPrescriptionItems(prescriptionID string) ([]TTMPrescriptionItem, error) {
	rows, err := r.db.DB.Query(`SELECT id, prescription_id, COALESCE(formula_id::text,''), COALESCE(formula_name,''),
		COALESCE(herb_id::text,''), COALESCE(herb_name,''), amount, adjusted_amount, COALESCE(unit,''), COALESCE(usage_instruction,'')
		FROM ttm_prescription_items WHERE prescription_id=$1 ORDER BY created_at`, prescriptionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []TTMPrescriptionItem
	for rows.Next() {
		item := TTMPrescriptionItem{}
		if err := rows.Scan(&item.ID, &item.PrescriptionID, &item.FormulaID, &item.FormulaName, &item.HerbID, &item.HerbName, &item.Amount, &item.AdjustedAmount, &item.Unit, &item.UsageInstruction); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *Repository) UpdatePrescriptionStatus(tenantID, id, status string) error {
	_, err := r.db.DB.Exec(`UPDATE ttm_prescriptions SET status=$1, updated_at=$2 WHERE id=$3 AND tenant_id=$4`, status, time.Now(), id, tenantID)
	return err
}

// ==================== Packages ====================

func (r *Repository) CreatePackage(p *TTMPackage) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	p.IsActive = true
	_, err := r.db.DB.Exec(`INSERT INTO ttm_packages (id, tenant_id, name, description, original_price, selling_price, total_sessions, validity_days, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		p.ID, p.TenantID, p.Name, p.Description, p.OriginalPrice, p.SellingPrice, p.TotalSessions, p.ValidityDays, p.IsActive, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}
	for i := range p.Items {
		item := &p.Items[i]
		item.ID = uuid.New().String()
		item.PackageID = p.ID
		r.db.DB.Exec(`INSERT INTO ttm_package_items (id, package_id, treatment_type_id, treatment_name, sessions, sort_order, created_at)
			VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7)`,
			item.ID, item.PackageID, item.TreatmentTypeID, item.TreatmentName, item.Sessions, item.SortOrder, time.Now())
	}
	return nil
}

func (r *Repository) GetPackage(tenantID, id string) (*TTMPackage, error) {
	p := &TTMPackage{}
	err := r.db.DB.QueryRow(`SELECT id, tenant_id, name, COALESCE(description,''), original_price, selling_price, total_sessions, validity_days, is_active, created_at, updated_at
		FROM ttm_packages WHERE id=$1 AND tenant_id=$2`, id, tenantID).Scan(
		&p.ID, &p.TenantID, &p.Name, &p.Description, &p.OriginalPrice, &p.SellingPrice, &p.TotalSessions, &p.ValidityDays, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	items, _ := r.ListPackageItems(p.ID)
	p.Items = items
	return p, nil
}

func (r *Repository) ListPackages(tenantID string) ([]*TTMPackage, error) {
	rows, err := r.db.DB.Query(`SELECT id, tenant_id, name, COALESCE(description,''), original_price, selling_price, total_sessions, validity_days, is_active, created_at, updated_at
		FROM ttm_packages WHERE tenant_id=$1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMPackage
	for rows.Next() {
		p := &TTMPackage{}
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Description, &p.OriginalPrice, &p.SellingPrice, &p.TotalSessions, &p.ValidityDays, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		items, _ := r.ListPackageItems(p.ID)
		p.Items = items
		list = append(list, p)
	}
	return list, nil
}

func (r *Repository) ListPackageItems(packageID string) ([]TTMPackageItem, error) {
	rows, err := r.db.DB.Query(`SELECT pi.id, pi.package_id, COALESCE(pi.treatment_type_id::text,''), COALESCE(pi.treatment_name,''), pi.sessions, pi.sort_order
		FROM ttm_package_items pi WHERE pi.package_id=$1 ORDER BY pi.sort_order`, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []TTMPackageItem
	for rows.Next() {
		item := TTMPackageItem{}
		if err := rows.Scan(&item.ID, &item.PackageID, &item.TreatmentTypeID, &item.TreatmentName, &item.Sessions, &item.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *Repository) UpdatePackage(p *TTMPackage) error {
	p.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE ttm_packages SET name=$1, description=$2, original_price=$3, selling_price=$4, total_sessions=$5, validity_days=$6, is_active=$7, updated_at=$8
		WHERE id=$9 AND tenant_id=$10`,
		p.Name, p.Description, p.OriginalPrice, p.SellingPrice, p.TotalSessions, p.ValidityDays, p.IsActive, p.UpdatedAt, p.ID, p.TenantID)
	if err != nil {
		return err
	}
	r.db.DB.Exec(`DELETE FROM ttm_package_items WHERE package_id=$1`, p.ID)
	for i := range p.Items {
		item := &p.Items[i]
		item.ID = uuid.New().String()
		item.PackageID = p.ID
		r.db.DB.Exec(`INSERT INTO ttm_package_items (id, package_id, treatment_type_id, treatment_name, sessions, sort_order, created_at)
			VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7)`,
			item.ID, item.PackageID, item.TreatmentTypeID, item.TreatmentName, item.Sessions, item.SortOrder, time.Now())
	}
	return nil
}

func (r *Repository) DeletePackage(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_packages WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// ---- Purchases ----

func (r *Repository) CreatePurchase(p *TTMPackagePurchase) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	p.PurchasedAt = time.Now()
	p.Status = "active"
	p.RemainingSessions = p.TotalSessions

	dateStr := p.CreatedAt.Format("20060102")
	var count int
	r.db.DB.QueryRow(`SELECT COUNT(*)+1 FROM ttm_package_purchases WHERE tenant_id=$1`, p.TenantID).Scan(&count)
	p.PurchaseNumber = fmt.Sprintf("TTMPKG-%s-%03d", dateStr, count)

	// Get validity days
	var validityDays int
	r.db.DB.QueryRow(`SELECT validity_days FROM ttm_packages WHERE id=$1`, p.PackageID).Scan(&validityDays)
	if validityDays > 0 {
		exp := p.PurchasedAt.AddDate(0, 0, validityDays)
		p.ExpiresAt = &exp
	}

	_, err := r.db.DB.Exec(`INSERT INTO ttm_package_purchases (id, tenant_id, package_id, package_name, patient_id, purchase_number, price_paid,
		total_sessions, used_sessions, remaining_sessions, status, purchased_at, expires_at, notes, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
		p.ID, p.TenantID, p.PackageID, p.PackageName, p.PatientID, p.PurchaseNumber, p.PricePaid,
		p.TotalSessions, p.UsedSessions, p.RemainingSessions, p.Status, p.PurchasedAt, p.ExpiresAt, p.Notes, p.CreatedBy, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *Repository) GetPurchase(tenantID, id string) (*TTMPackagePurchase, error) {
	p := &TTMPackagePurchase{}
	query := `SELECT pp.id, pp.tenant_id, pp.package_id, COALESCE(pp.package_name,''), pp.patient_id, COALESCE(pt.first_name||' '||pt.last_name,''),
		pp.purchase_number, pp.price_paid, pp.total_sessions, pp.used_sessions, pp.remaining_sessions, pp.status,
		pp.purchased_at, pp.expires_at, COALESCE(pp.notes,''), COALESCE(pp.created_by,''), pp.created_at, pp.updated_at
		FROM ttm_package_purchases pp LEFT JOIN patients pt ON pp.patient_id=pt.id
		WHERE pp.id=$1 AND pp.tenant_id=$2`
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&p.ID, &p.TenantID, &p.PackageID, &p.PackageName, &p.PatientID, &p.PatientName,
		&p.PurchaseNumber, &p.PricePaid, &p.TotalSessions, &p.UsedSessions, &p.RemainingSessions, &p.Status,
		&p.PurchasedAt, &p.ExpiresAt, &p.Notes, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) ListPurchases(tenantID, patientID, status string) ([]*TTMPackagePurchase, error) {
	query := `SELECT pp.id, pp.tenant_id, pp.package_id, COALESCE(pp.package_name,''), pp.patient_id, COALESCE(pt.first_name||' '||pt.last_name,''),
		pp.purchase_number, pp.price_paid, pp.total_sessions, pp.used_sessions, pp.remaining_sessions, pp.status,
		pp.purchased_at, pp.expires_at, COALESCE(pp.notes,''), COALESCE(pp.created_by,''), pp.created_at, pp.updated_at
		FROM ttm_package_purchases pp LEFT JOIN patients pt ON pp.patient_id=pt.id
		WHERE pp.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if patientID != "" {
		query += fmt.Sprintf(" AND pp.patient_id=$%d", idx)
		args = append(args, patientID)
		idx++
	}
	if status != "" {
		query += fmt.Sprintf(" AND pp.status=$%d", idx)
		args = append(args, status)
		idx++
	}
	query += " ORDER BY pp.created_at DESC LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMPackagePurchase
	for rows.Next() {
		p := &TTMPackagePurchase{}
		if err := rows.Scan(&p.ID, &p.TenantID, &p.PackageID, &p.PackageName, &p.PatientID, &p.PatientName,
			&p.PurchaseNumber, &p.PricePaid, &p.TotalSessions, &p.UsedSessions, &p.RemainingSessions, &p.Status,
			&p.PurchasedAt, &p.ExpiresAt, &p.Notes, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

// UsePackageSession deducts one session in a transaction (auto-deduct).
func (r *Repository) UsePackageSession(tenantID, purchaseID, packageItemID, therapistID, notes, createdBy string) (*TTMPackageUsageLog, error) {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var remaining int
	var patientID, status string
	err = tx.QueryRow(`SELECT remaining_sessions, patient_id, status FROM ttm_package_purchases WHERE tenant_id=$1 AND id=$2 FOR UPDATE`,
		tenantID, purchaseID).Scan(&remaining, &patientID, &status)
	if err != nil {
		return nil, fmt.Errorf("ไม่พบการซื้อแพ็กเกจ")
	}
	if status != "active" {
		return nil, fmt.Errorf("แพ็กเกจนี้ไม่ได้อยู่ในสถานะใช้งาน (สถานะ: %s)", status)
	}
	if remaining <= 0 {
		return nil, fmt.Errorf("แพ็กเกจนี้ใช้ครบแล้ว")
	}

	// Get package item info
	var treatmentTypeID, treatmentName string
	if packageItemID != "" {
		err = tx.QueryRow(`SELECT COALESCE(treatment_type_id::text,''), COALESCE(treatment_name,'') FROM ttm_package_items WHERE id=$1`, packageItemID).Scan(&treatmentTypeID, &treatmentName)
		if err != nil {
			treatmentName = ""
		}
	}

	log := &TTMPackageUsageLog{
		ID:              uuid.New().String(),
		TenantID:        tenantID,
		PurchaseID:      purchaseID,
		PackageItemID:   packageItemID,
		TreatmentTypeID: treatmentTypeID,
		TreatmentName:   treatmentName,
		TherapistID:     therapistID,
		PatientID:       patientID,
		Notes:           notes,
		UsedAt:          time.Now(),
		CreatedBy:       createdBy,
		CreatedAt:       time.Now(),
	}

	_, err = tx.Exec(`INSERT INTO ttm_package_usage_logs (id, tenant_id, purchase_id, package_item_id, treatment_type_id, treatment_name, therapist_id, patient_id, notes, used_at, created_by, created_at)
		VALUES ($1,$2,$3,NULLIF($4,'')::uuid,NULLIF($5,'')::uuid,$6,$7,$8,$9,$10,$11,$12)`,
		log.ID, log.TenantID, log.PurchaseID, log.PackageItemID, log.TreatmentTypeID, log.TreatmentName, log.TherapistID, log.PatientID, log.Notes, log.UsedAt, log.CreatedBy, log.CreatedAt)
	if err != nil {
		return nil, err
	}

	newRemaining := remaining - 1
	newStatus := "active"
	if newRemaining <= 0 {
		newStatus = "completed"
	}
	_, err = tx.Exec(`UPDATE ttm_package_purchases SET used_sessions=used_sessions+1, remaining_sessions=$1, status=$2, updated_at=NOW()
		WHERE tenant_id=$3 AND id=$4`, newRemaining, newStatus, tenantID, purchaseID)
	if err != nil {
		return nil, err
	}

	return log, tx.Commit()
}

func (r *Repository) ListUsageLogs(tenantID, purchaseID string) ([]*TTMPackageUsageLog, error) {
	query := `SELECT ul.id, ul.tenant_id, ul.purchase_id, COALESCE(ul.package_item_id::text,''), COALESCE(ul.treatment_type_id::text,''),
		COALESCE(ul.treatment_name,''), COALESCE(ul.therapist_id,''), ul.patient_id, COALESCE(pt.first_name||' '||pt.last_name,''),
		COALESCE(ul.notes,''), ul.used_at, COALESCE(ul.created_by,''), ul.created_at
		FROM ttm_package_usage_logs ul LEFT JOIN patients pt ON ul.patient_id=pt.id
		WHERE ul.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if purchaseID != "" {
		query += fmt.Sprintf(" AND ul.purchase_id=$%d", idx)
		args = append(args, purchaseID)
		idx++
	}
	query += " ORDER BY ul.used_at DESC LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMPackageUsageLog
	for rows.Next() {
		l := &TTMPackageUsageLog{}
		if err := rows.Scan(&l.ID, &l.TenantID, &l.PurchaseID, &l.PackageItemID, &l.TreatmentTypeID, &l.TreatmentName, &l.TherapistID, &l.PatientID, &l.PatientName, &l.Notes, &l.UsedAt, &l.CreatedBy, &l.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, nil
}

// ==================== Appointments ====================

func (r *Repository) CreateAppointment(a *TTMAppointment) error {
	a.ID = uuid.New().String()
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()
	if a.Status == "" {
		a.Status = "scheduled"
	}
	_, err := r.db.DB.Exec(`INSERT INTO ttm_appointments (id, tenant_id, patient_id, appointment_type, appointment_date, start_time, end_time, package_purchase_id, therapist_id, status, notes, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5::date,$6,$7,NULLIF($8,'')::uuid,$9,$10,$11,$12,$13)`,
		a.ID, a.TenantID, a.PatientID, a.AppointmentType, a.AppointmentDate, a.StartTime, a.EndTime, a.PackagePurchaseID, a.TherapistID, a.Status, a.Notes, a.CreatedAt, a.UpdatedAt)
	return err
}

func (r *Repository) GetAppointment(tenantID, id string) (*TTMAppointment, error) {
	a := &TTMAppointment{}
	err := r.db.DB.QueryRow(`SELECT ap.id, ap.tenant_id, ap.patient_id, ap.appointment_type, ap.appointment_date::text,
		COALESCE(ap.start_time,''), COALESCE(ap.end_time,''), COALESCE(ap.package_purchase_id::text,''), COALESCE(ap.therapist_id,''),
		ap.status, COALESCE(ap.notes,''), COALESCE(pt.first_name||' '||pt.last_name,''), ap.created_at, ap.updated_at
		FROM ttm_appointments ap LEFT JOIN patients pt ON ap.patient_id=pt.id
		WHERE ap.id=$1 AND ap.tenant_id=$2`, id, tenantID).Scan(
		&a.ID, &a.TenantID, &a.PatientID, &a.AppointmentType, &a.AppointmentDate,
		&a.StartTime, &a.EndTime, &a.PackagePurchaseID, &a.TherapistID,
		&a.Status, &a.Notes, &a.PatientName, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *Repository) ListAppointments(tenantID, date, appointmentType string) ([]*TTMAppointment, error) {
	query := `SELECT ap.id, ap.tenant_id, ap.patient_id, ap.appointment_type, ap.appointment_date::text,
		COALESCE(ap.start_time,''), COALESCE(ap.end_time,''), COALESCE(ap.package_purchase_id::text,''), COALESCE(ap.therapist_id,''),
		ap.status, COALESCE(ap.notes,''), COALESCE(pt.first_name||' '||pt.last_name,''), ap.created_at, ap.updated_at
		FROM ttm_appointments ap LEFT JOIN patients pt ON ap.patient_id=pt.id
		WHERE ap.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if date != "" {
		query += fmt.Sprintf(" AND ap.appointment_date=$%d::date", idx)
		args = append(args, date)
		idx++
	}
	if appointmentType != "" {
		query += fmt.Sprintf(" AND ap.appointment_type=$%d", idx)
		args = append(args, appointmentType)
		idx++
	}
	query += " ORDER BY ap.appointment_date DESC, ap.start_time LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMAppointment
	for rows.Next() {
		a := &TTMAppointment{}
		if err := rows.Scan(&a.ID, &a.TenantID, &a.PatientID, &a.AppointmentType, &a.AppointmentDate,
			&a.StartTime, &a.EndTime, &a.PackagePurchaseID, &a.TherapistID,
			&a.Status, &a.Notes, &a.PatientName, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}

func (r *Repository) UpdateAppointment(a *TTMAppointment) error {
	a.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE ttm_appointments SET appointment_type=$1, appointment_date=$2::date, start_time=$3, end_time=$4,
		therapist_id=$5, status=$6, notes=$7, updated_at=$8
		WHERE id=$9 AND tenant_id=$10`,
		a.AppointmentType, a.AppointmentDate, a.StartTime, a.EndTime, a.TherapistID, a.Status, a.Notes, a.UpdatedAt, a.ID, a.TenantID)
	return err
}

func (r *Repository) UpdateAppointmentStatus(tenantID, id, status string) error {
	_, err := r.db.DB.Exec(`UPDATE ttm_appointments SET status=$1, updated_at=$2 WHERE id=$3 AND tenant_id=$4`, status, time.Now(), id, tenantID)
	return err
}

func (r *Repository) DeleteAppointment(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_appointments WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// ==================== Assessments ====================

func (r *Repository) CreateAssessment(a *TTMAssessment) error {
	a.ID = uuid.New().String()
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()
	if a.AssessedAt.IsZero() {
		a.AssessedAt = time.Now()
	}
	if a.ROMData == "" {
		a.ROMData = "{}"
	}
	_, err := r.db.DB.Exec(`INSERT INTO ttm_assessments (id, tenant_id, patient_id, record_id, treatment_id, phase, pain_score, rom_data, notes, assessed_at, created_at, updated_at)
		VALUES ($1,$2,$3,NULLIF($4,'')::uuid,NULLIF($5,'')::uuid,$6,$7,$8::jsonb,$9,$10,$11,$12)`,
		a.ID, a.TenantID, a.PatientID, a.RecordID, a.TreatmentID, a.Phase, a.PainScore, a.ROMData, a.Notes, a.AssessedAt, a.CreatedAt, a.UpdatedAt)
	return err
}

func (r *Repository) GetAssessment(tenantID, id string) (*TTMAssessment, error) {
	a := &TTMAssessment{}
	err := r.db.DB.QueryRow(`SELECT a.id, a.tenant_id, a.patient_id, COALESCE(a.record_id::text,''), COALESCE(a.treatment_id::text,''),
		a.phase, a.pain_score, COALESCE(a.rom_data::text,'{}'), COALESCE(a.notes,''), a.assessed_at,
		COALESCE(pt.first_name||' '||pt.last_name,''), a.created_at, a.updated_at
		FROM ttm_assessments a LEFT JOIN patients pt ON a.patient_id=pt.id
		WHERE a.id=$1 AND a.tenant_id=$2`, id, tenantID).Scan(
		&a.ID, &a.TenantID, &a.PatientID, &a.RecordID, &a.TreatmentID, &a.Phase, &a.PainScore, &a.ROMData, &a.Notes, &a.AssessedAt, &a.PatientName, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *Repository) ListAssessments(tenantID, patientID, recordID, phase string) ([]*TTMAssessment, error) {
	query := `SELECT a.id, a.tenant_id, a.patient_id, COALESCE(a.record_id::text,''), COALESCE(a.treatment_id::text,''),
		a.phase, a.pain_score, COALESCE(a.rom_data::text,'{}'), COALESCE(a.notes,''), a.assessed_at,
		COALESCE(pt.first_name||' '||pt.last_name,''), a.created_at, a.updated_at
		FROM ttm_assessments a LEFT JOIN patients pt ON a.patient_id=pt.id
		WHERE a.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if patientID != "" {
		query += fmt.Sprintf(" AND a.patient_id=$%d", idx)
		args = append(args, patientID)
		idx++
	}
	if recordID != "" {
		query += fmt.Sprintf(" AND a.record_id=$%d::uuid", idx)
		args = append(args, recordID)
		idx++
	}
	if phase != "" {
		query += fmt.Sprintf(" AND a.phase=$%d", idx)
		args = append(args, phase)
		idx++
	}
	query += " ORDER BY a.assessed_at DESC LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*TTMAssessment
	for rows.Next() {
		a := &TTMAssessment{}
		if err := rows.Scan(&a.ID, &a.TenantID, &a.PatientID, &a.RecordID, &a.TreatmentID, &a.Phase, &a.PainScore, &a.ROMData, &a.Notes, &a.AssessedAt, &a.PatientName, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}

func (r *Repository) UpdateAssessment(a *TTMAssessment) error {
	a.UpdatedAt = time.Now()
	if a.ROMData == "" {
		a.ROMData = "{}"
	}
	_, err := r.db.DB.Exec(`UPDATE ttm_assessments SET phase=$1, pain_score=$2, rom_data=$3::jsonb, notes=$4, assessed_at=$5, updated_at=$6
		WHERE id=$7 AND tenant_id=$8`,
		a.Phase, a.PainScore, a.ROMData, a.Notes, a.AssessedAt, a.UpdatedAt, a.ID, a.TenantID)
	return err
}

func (r *Repository) DeleteAssessment(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM ttm_assessments WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// CompareAssessments returns pre/post pair for a record (or patient if recordID empty).
func (r *Repository) CompareAssessments(tenantID, patientID, recordID string) (*AssessmentCompare, error) {
	pre := &TTMAssessment{}
	post := &TTMAssessment{}
	baseQuery := `SELECT a.id, a.tenant_id, a.patient_id, COALESCE(a.record_id::text,''), COALESCE(a.treatment_id::text,''),
		a.phase, a.pain_score, COALESCE(a.rom_data::text,'{}'), COALESCE(a.notes,''), a.assessed_at,
		COALESCE(pt.first_name||' '||pt.last_name,''), a.created_at, a.updated_at
		FROM ttm_assessments a LEFT JOIN patients pt ON a.patient_id=pt.id
		WHERE a.tenant_id=$1 AND a.patient_id=$2 AND a.phase=$3`
	args := []interface{}{tenantID, patientID, "pre"}
	if recordID != "" {
		baseQuery += " AND a.record_id=$4::uuid"
		args = append(args, recordID)
	}
	baseQuery += " ORDER BY a.assessed_at DESC LIMIT 1"
	err := r.db.DB.QueryRow(baseQuery, args...).Scan(
		&pre.ID, &pre.TenantID, &pre.PatientID, &pre.RecordID, &pre.TreatmentID, &pre.Phase, &pre.PainScore, &pre.ROMData, &pre.Notes, &pre.AssessedAt, &pre.PatientName, &pre.CreatedAt, &pre.UpdatedAt)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if err == sql.ErrNoRows {
		pre = nil
	}

	args2 := []interface{}{tenantID, patientID, "post"}
	if recordID != "" {
		args2 = append(args2, recordID)
	}
	postQuery := `SELECT a.id, a.tenant_id, a.patient_id, COALESCE(a.record_id::text,''), COALESCE(a.treatment_id::text,''),
		a.phase, a.pain_score, COALESCE(a.rom_data::text,'{}'), COALESCE(a.notes,''), a.assessed_at,
		COALESCE(pt.first_name||' '||pt.last_name,''), a.created_at, a.updated_at
		FROM ttm_assessments a LEFT JOIN patients pt ON a.patient_id=pt.id
		WHERE a.tenant_id=$1 AND a.patient_id=$2 AND a.phase=$3`
	if recordID != "" {
		postQuery += " AND a.record_id=$4::uuid"
	}
	postQuery += " ORDER BY a.assessed_at DESC LIMIT 1"
	err = r.db.DB.QueryRow(postQuery, args2...).Scan(
		&post.ID, &post.TenantID, &post.PatientID, &post.RecordID, &post.TreatmentID, &post.Phase, &post.PainScore, &post.ROMData, &post.Notes, &post.AssessedAt, &post.PatientName, &post.CreatedAt, &post.UpdatedAt)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if err == sql.ErrNoRows {
		post = nil
	}

	return &AssessmentCompare{Pre: pre, Post: post}, nil
}
