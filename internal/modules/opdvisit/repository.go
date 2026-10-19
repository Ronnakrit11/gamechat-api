package opdvisit

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/clinicledger"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) nextVisitNumber(tenantID string) string {
	var count int
	today := time.Now().Format("20060102")
	r.db.DB.QueryRow(`SELECT COUNT(*) FROM opd_visits WHERE tenant_id = $1 AND visit_date = CURRENT_DATE`, tenantID).Scan(&count)
	return fmt.Sprintf("OPD-%s-%03d", today, count+1)
}

func (r *Repository) Create(v *OPDVisit) error {
	v.ID = uuid.New().String()
	v.CreatedAt = time.Now()
	v.UpdatedAt = time.Now()
	if v.VisitNumber == "" {
		v.VisitNumber = r.nextVisitNumber(v.TenantID)
	}

	query := `
		INSERT INTO opd_visits (id, tenant_id, patient_id, doctor_id, appointment_id, visit_number, visit_date, visit_type,
			chief_complaint, present_illness, physical_exam,
			vital_bp, vital_hr, vital_temp, vital_rr, vital_spo2, vital_weight, vital_height, vital_bmi,
			diagnosis, icd10_code, treatment_plan, procedures_done,
			doctor_fee, doctor_fee_auto, status, notes, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, NULLIF($4,'')::uuid, NULLIF($5,'')::uuid, $6, $7, $8,
			$9, $10, $11,
			$12, $13, $14, $15, $16, $17, $18, $19,
			$20, $21, $22, $23,
			$24, $25, $26, $27, $28, $29, $30)
	`
	_, err := r.db.DB.Exec(query,
		v.ID, v.TenantID, v.PatientID, v.DoctorID, v.AppointmentID, v.VisitNumber, v.VisitDate, v.VisitType,
		v.ChiefComplaint, v.PresentIllness, v.PhysicalExam,
		v.VitalBP, v.VitalHR, v.VitalTemp, v.VitalRR, v.VitalSpO2, v.VitalWeight, v.VitalHeight, v.VitalBMI,
		v.Diagnosis, v.ICD10Code, v.TreatmentPlan, v.ProceduresDone,
		v.DoctorFee, v.DoctorFeeAuto, v.Status, v.Notes, v.CreatedBy, v.CreatedAt, v.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*OPDVisit, error) {
	query := `
		SELECT v.id, v.tenant_id, v.patient_id, COALESCE(v.doctor_id::text, ''), COALESCE(v.appointment_id::text, ''),
			COALESCE(v.visit_number, ''), v.visit_date::text, COALESCE(v.visit_type, 'new'),
			COALESCE(v.chief_complaint, ''), COALESCE(v.present_illness, ''), COALESCE(v.physical_exam, ''),
			COALESCE(v.vital_bp, ''), v.vital_hr, v.vital_temp, v.vital_rr, v.vital_spo2, v.vital_weight, v.vital_height, v.vital_bmi,
			COALESCE(v.diagnosis, ''), COALESCE(v.icd10_code, ''), COALESCE(v.treatment_plan, ''), COALESCE(v.procedures_done, ''),
			v.doctor_fee, v.doctor_fee_auto, v.status, COALESCE(v.notes, ''), COALESCE(v.created_by, ''),
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''),
			v.created_at, v.updated_at
		FROM opd_visits v
		LEFT JOIN patients p ON v.patient_id = p.id
		LEFT JOIN doctors d ON v.doctor_id = d.id
		WHERE v.id = $1 AND v.tenant_id = $2
	`
	v := &OPDVisit{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&v.ID, &v.TenantID, &v.PatientID, &v.DoctorID, &v.AppointmentID,
		&v.VisitNumber, &v.VisitDate, &v.VisitType,
		&v.ChiefComplaint, &v.PresentIllness, &v.PhysicalExam,
		&v.VitalBP, &v.VitalHR, &v.VitalTemp, &v.VitalRR, &v.VitalSpO2, &v.VitalWeight, &v.VitalHeight, &v.VitalBMI,
		&v.Diagnosis, &v.ICD10Code, &v.TreatmentPlan, &v.ProceduresDone,
		&v.DoctorFee, &v.DoctorFeeAuto, &v.Status, &v.Notes, &v.CreatedBy,
		&v.PatientName, &v.DoctorName,
		&v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (r *Repository) List(tenantID, date, patientID, status string) ([]*OPDVisit, error) {
	query := `
		SELECT v.id, v.tenant_id, v.patient_id, COALESCE(v.doctor_id::text, ''), COALESCE(v.appointment_id::text, ''),
			COALESCE(v.visit_number, ''), v.visit_date::text, COALESCE(v.visit_type, 'new'),
			COALESCE(v.chief_complaint, ''), COALESCE(v.present_illness, ''), COALESCE(v.physical_exam, ''),
			COALESCE(v.vital_bp, ''), v.vital_hr, v.vital_temp, v.vital_rr, v.vital_spo2, v.vital_weight, v.vital_height, v.vital_bmi,
			COALESCE(v.diagnosis, ''), COALESCE(v.icd10_code, ''), COALESCE(v.treatment_plan, ''), COALESCE(v.procedures_done, ''),
			v.doctor_fee, v.doctor_fee_auto, v.status, COALESCE(v.notes, ''), COALESCE(v.created_by, ''),
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''),
			v.created_at, v.updated_at
		FROM opd_visits v
		LEFT JOIN patients p ON v.patient_id = p.id
		LEFT JOIN doctors d ON v.doctor_id = d.id
		WHERE v.tenant_id = $1
	`
	args := []interface{}{tenantID}
	idx := 2

	if date != "" {
		query += fmt.Sprintf(" AND v.visit_date = $%d", idx)
		args = append(args, date)
		idx++
	}
	if patientID != "" {
		query += fmt.Sprintf(" AND v.patient_id = $%d", idx)
		args = append(args, patientID)
		idx++
	}
	if status != "" {
		query += fmt.Sprintf(" AND v.status = $%d", idx)
		args = append(args, status)
		idx++
	}

	query += " ORDER BY v.created_at DESC"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var visits []*OPDVisit
	for rows.Next() {
		v := &OPDVisit{}
		if err := rows.Scan(
			&v.ID, &v.TenantID, &v.PatientID, &v.DoctorID, &v.AppointmentID,
			&v.VisitNumber, &v.VisitDate, &v.VisitType,
			&v.ChiefComplaint, &v.PresentIllness, &v.PhysicalExam,
			&v.VitalBP, &v.VitalHR, &v.VitalTemp, &v.VitalRR, &v.VitalSpO2, &v.VitalWeight, &v.VitalHeight, &v.VitalBMI,
			&v.Diagnosis, &v.ICD10Code, &v.TreatmentPlan, &v.ProceduresDone,
			&v.DoctorFee, &v.DoctorFeeAuto, &v.Status, &v.Notes, &v.CreatedBy,
			&v.PatientName, &v.DoctorName,
			&v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		visits = append(visits, v)
	}
	return visits, nil
}

func (r *Repository) Update(v *OPDVisit) error {
	v.UpdatedAt = time.Now()
	query := `
		UPDATE opd_visits
		SET doctor_id = NULLIF($1,'')::uuid, visit_type = $2,
			chief_complaint = $3, present_illness = $4, physical_exam = $5,
			vital_bp = $6, vital_hr = $7, vital_temp = $8, vital_rr = $9, vital_spo2 = $10, vital_weight = $11, vital_height = $12, vital_bmi = $13,
			diagnosis = $14, icd10_code = $15, treatment_plan = $16, procedures_done = $17,
			doctor_fee = $18, doctor_fee_auto = $19, notes = $20, updated_at = $21
		WHERE id = $22 AND tenant_id = $23
	`
	_, err := r.db.DB.Exec(query,
		v.DoctorID, v.VisitType,
		v.ChiefComplaint, v.PresentIllness, v.PhysicalExam,
		v.VitalBP, v.VitalHR, v.VitalTemp, v.VitalRR, v.VitalSpO2, v.VitalWeight, v.VitalHeight, v.VitalBMI,
		v.Diagnosis, v.ICD10Code, v.TreatmentPlan, v.ProceduresDone,
		v.DoctorFee, v.DoctorFeeAuto, v.Notes, v.UpdatedAt, v.ID, v.TenantID,
	)
	return err
}

func (r *Repository) UpdateStatus(tenantID, id, status string) error {
	query := `UPDATE opd_visits SET status = $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, status, time.Now(), id, tenantID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM opd_visits WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

// --- Visit Services (for Auto DF) ---

func (r *Repository) AddService(vs *OPDVisitService) error {
	vs.ID = uuid.New().String()
	vs.CreatedAt = time.Now()
	query := `
		INSERT INTO opd_visit_services (id, visit_id, service_id, service_name, price, doctor_fee, doctor_fee_type, notes, created_at)
		VALUES ($1, $2, NULLIF($3,'')::uuid, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query,
		vs.ID, vs.VisitID, vs.ServiceID, vs.ServiceName, vs.Price, vs.DoctorFee, vs.DoctorFeeType, vs.Notes, vs.CreatedAt,
	)
	return err
}

func (r *Repository) ListServices(visitID string) ([]*OPDVisitService, error) {
	query := `
		SELECT id, visit_id, COALESCE(service_id::text, ''), COALESCE(service_name, ''), price, doctor_fee, COALESCE(doctor_fee_type, 'fixed'), COALESCE(notes, ''), created_at
		FROM opd_visit_services
		WHERE visit_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.DB.Query(query, visitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []*OPDVisitService
	for rows.Next() {
		vs := &OPDVisitService{}
		if err := rows.Scan(
			&vs.ID, &vs.VisitID, &vs.ServiceID, &vs.ServiceName, &vs.Price, &vs.DoctorFee, &vs.DoctorFeeType, &vs.Notes, &vs.CreatedAt,
		); err != nil {
			return nil, err
		}
		services = append(services, vs)
	}
	return services, nil
}

func (r *Repository) DeleteService(visitID, serviceItemID string) error {
	query := `DELETE FROM opd_visit_services WHERE id = $1 AND visit_id = $2`
	_, err := r.db.DB.Exec(query, serviceItemID, visitID)
	return err
}

// CompleteWithAutoDF closes a visit: it sums the doctor fee from the visit's
// services (booked as a pending payable to the doctor) and records what the
// patient paid for those services as income in the ERP ledger.
func (r *Repository) CompleteWithAutoDF(tenantID, visitID string, pay PaymentInfo) (float64, error) {
	var serviceDF, totalPrice, manualDF float64
	query := `SELECT COALESCE(SUM(doctor_fee), 0), COALESCE(SUM(price), 0) FROM opd_visit_services WHERE visit_id = $1`
	if err := r.db.DB.QueryRow(query, visitID).Scan(&serviceDF, &totalPrice); err != nil {
		return 0, err
	}
	// A fee typed on the visit form ("ค่ามือ — override") wins over the services' total
	r.db.DB.QueryRow(`SELECT COALESCE(doctor_fee, 0) FROM opd_visits WHERE id = $1 AND tenant_id = $2`, visitID, tenantID).Scan(&manualDF)

	totalDF, auto := serviceDF, true
	if manualDF > 0 {
		totalDF, auto = manualDF, false
	}

	now := time.Now()
	updateQ := `UPDATE opd_visits SET doctor_fee = $1, doctor_fee_auto = $2, status = 'completed', updated_at = $3 WHERE id = $4 AND tenant_id = $5`
	if _, err := r.db.DB.Exec(updateQ, totalDF, auto, now, visitID, tenantID); err != nil {
		return 0, err
	}

	var visitNumber, patientName string
	r.db.DB.QueryRow(`SELECT COALESCE(v.visit_number,''), COALESCE(p.first_name||' '||p.last_name,'')
		FROM opd_visits v LEFT JOIN patients p ON v.patient_id=p.id WHERE v.id=$1`, visitID).Scan(&visitNumber, &patientName)

	_, err := clinicledger.New(r.db).RecordIncome(clinicledger.Income{
		TenantID:      tenantID,
		RefType:       clinicledger.RefOPDVisit,
		RefID:         visitID,
		Category:      clinicledger.CategoryTreatment,
		Description:   "ค่าหัตถการ " + visitNumber,
		CustomerName:  patientName,
		Amount:        totalPrice,
		PaymentMethod: pay.Method,
		BankAccountID: pay.BankAccountID,
		CreatedBy:     pay.CreatedBy,
		Source:        "treatment",
	})
	return totalDF, err
}

// Timeline — get all visits for a patient as timeline entries
func (r *Repository) GetTimeline(tenantID, patientID string) ([]*OPDVisit, error) {
	query := `
		SELECT v.id, v.tenant_id, v.patient_id, COALESCE(v.doctor_id::text, ''), COALESCE(v.appointment_id::text, ''),
			COALESCE(v.visit_number, ''), v.visit_date::text, COALESCE(v.visit_type, 'new'),
			COALESCE(v.chief_complaint, ''), COALESCE(v.present_illness, ''), COALESCE(v.physical_exam, ''),
			COALESCE(v.vital_bp, ''), v.vital_hr, v.vital_temp, v.vital_rr, v.vital_spo2, v.vital_weight, v.vital_height, v.vital_bmi,
			COALESCE(v.diagnosis, ''), COALESCE(v.icd10_code, ''), COALESCE(v.treatment_plan, ''), COALESCE(v.procedures_done, ''),
			v.doctor_fee, v.doctor_fee_auto, v.status, COALESCE(v.notes, ''), COALESCE(v.created_by, ''),
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''),
			v.created_at, v.updated_at
		FROM opd_visits v
		LEFT JOIN patients p ON v.patient_id = p.id
		LEFT JOIN doctors d ON v.doctor_id = d.id
		WHERE v.tenant_id = $1 AND v.patient_id = $2
		ORDER BY v.visit_date DESC, v.created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var visits []*OPDVisit
	for rows.Next() {
		v := &OPDVisit{}
		if err := rows.Scan(
			&v.ID, &v.TenantID, &v.PatientID, &v.DoctorID, &v.AppointmentID,
			&v.VisitNumber, &v.VisitDate, &v.VisitType,
			&v.ChiefComplaint, &v.PresentIllness, &v.PhysicalExam,
			&v.VitalBP, &v.VitalHR, &v.VitalTemp, &v.VitalRR, &v.VitalSpO2, &v.VitalWeight, &v.VitalHeight, &v.VitalBMI,
			&v.Diagnosis, &v.ICD10Code, &v.TreatmentPlan, &v.ProceduresDone,
			&v.DoctorFee, &v.DoctorFeeAuto, &v.Status, &v.Notes, &v.CreatedBy,
			&v.PatientName, &v.DoctorName,
			&v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		visits = append(visits, v)
	}
	return visits, nil
}
