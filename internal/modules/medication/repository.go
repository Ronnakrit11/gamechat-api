package medication

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements MedicationRepository.
var _ MedicationRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// ---- Medication CRUD ----

func (r *Repository) CreateMedication(m *Medication) error {
	m.ID = uuid.New().String()
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()

	query := `
		INSERT INTO medications (id, tenant_id, name, generic_name, unit, price, stock, min_stock, description, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.DB.Exec(query,
		m.ID, m.TenantID, m.Name, m.GenericName, m.Unit, m.Price, m.Stock, m.MinStock, m.Description, m.IsActive,
		m.CreatedAt, m.UpdatedAt,
	)
	return err
}

func (r *Repository) GetMedicationByID(tenantID, id string) (*Medication, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(generic_name,''), COALESCE(unit,''), price, stock, min_stock, COALESCE(description,''), is_active, created_at, updated_at
		FROM medications WHERE id = $1 AND tenant_id = $2
	`
	m := &Medication{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&m.ID, &m.TenantID, &m.Name, &m.GenericName, &m.Unit, &m.Price, &m.Stock, &m.MinStock, &m.Description, &m.IsActive,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *Repository) ListMedications(tenantID string) ([]*Medication, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(generic_name,''), COALESCE(unit,''), price, stock, min_stock, COALESCE(description,''), is_active, created_at, updated_at
		FROM medications WHERE tenant_id = $1 ORDER BY name ASC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var meds []*Medication
	for rows.Next() {
		m := &Medication{}
		if err := rows.Scan(
			&m.ID, &m.TenantID, &m.Name, &m.GenericName, &m.Unit, &m.Price, &m.Stock, &m.MinStock, &m.Description, &m.IsActive,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		meds = append(meds, m)
	}
	return meds, nil
}

func (r *Repository) ListLowStock(tenantID string) ([]*Medication, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(generic_name,''), COALESCE(unit,''), price, stock, min_stock, COALESCE(description,''), is_active, created_at, updated_at
		FROM medications WHERE tenant_id = $1 AND stock <= min_stock AND is_active = true ORDER BY stock ASC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var meds []*Medication
	for rows.Next() {
		m := &Medication{}
		if err := rows.Scan(
			&m.ID, &m.TenantID, &m.Name, &m.GenericName, &m.Unit, &m.Price, &m.Stock, &m.MinStock, &m.Description, &m.IsActive,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		meds = append(meds, m)
	}
	return meds, nil
}

func (r *Repository) UpdateMedication(m *Medication) error {
	m.UpdatedAt = time.Now()
	query := `
		UPDATE medications SET name=$1, generic_name=$2, unit=$3, price=$4, stock=$5, min_stock=$6, description=$7, is_active=$8, updated_at=$9
		WHERE id=$10 AND tenant_id=$11
	`
	_, err := r.db.DB.Exec(query,
		m.Name, m.GenericName, m.Unit, m.Price, m.Stock, m.MinStock, m.Description, m.IsActive, m.UpdatedAt, m.ID, m.TenantID,
	)
	return err
}

func (r *Repository) DeleteMedication(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM medications WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

func (r *Repository) AdjustStock(tenantID, id string, delta int) error {
	query := `UPDATE medications SET stock = stock + $1, updated_at = $2 WHERE id = $3 AND tenant_id = $4`
	_, err := r.db.DB.Exec(query, delta, time.Now(), id, tenantID)
	return err
}

// ---- Prescription CRUD ----

func (r *Repository) CreatePrescription(p *Prescription) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	query := `
		INSERT INTO prescriptions (id, tenant_id, treatment_record_id, patient_id, doctor_id, status, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NULLIF($5,'')::uuid, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query,
		p.ID, p.TenantID, p.TreatmentRecordID, p.PatientID, p.DoctorID, p.Status, p.Notes,
		p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *Repository) GetPrescriptionByID(tenantID, id string) (*Prescription, error) {
	query := `
		SELECT pr.id, pr.tenant_id, pr.treatment_record_id, pr.patient_id, COALESCE(pr.doctor_id::text,''), pr.status, COALESCE(pr.notes,''),
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''),
			pr.created_at, pr.updated_at
		FROM prescriptions pr
		LEFT JOIN patients p ON pr.patient_id = p.id
		LEFT JOIN doctors d ON pr.doctor_id = d.id
		WHERE pr.id = $1 AND pr.tenant_id = $2
	`
	pres := &Prescription{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&pres.ID, &pres.TenantID, &pres.TreatmentRecordID, &pres.PatientID, &pres.DoctorID, &pres.Status, &pres.Notes,
		&pres.PatientName, &pres.DoctorName,
		&pres.CreatedAt, &pres.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	items, _ := r.ListPrescriptionItems(id)
	pres.Items = items

	return pres, nil
}

func (r *Repository) ListPrescriptionsByPatient(tenantID, patientID string) ([]*Prescription, error) {
	query := `
		SELECT pr.id, pr.tenant_id, pr.treatment_record_id, pr.patient_id, COALESCE(pr.doctor_id::text,''), pr.status, COALESCE(pr.notes,''),
			COALESCE(p.first_name || ' ' || p.last_name, ''), COALESCE(d.name, ''),
			pr.created_at, pr.updated_at
		FROM prescriptions pr
		LEFT JOIN patients p ON pr.patient_id = p.id
		LEFT JOIN doctors d ON pr.doctor_id = d.id
		WHERE pr.tenant_id = $1 AND pr.patient_id = $2
		ORDER BY pr.created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prescriptions []*Prescription
	for rows.Next() {
		pres := &Prescription{}
		if err := rows.Scan(
			&pres.ID, &pres.TenantID, &pres.TreatmentRecordID, &pres.PatientID, &pres.DoctorID, &pres.Status, &pres.Notes,
			&pres.PatientName, &pres.DoctorName,
			&pres.CreatedAt, &pres.UpdatedAt,
		); err != nil {
			return nil, err
		}
		prescriptions = append(prescriptions, pres)
	}
	return prescriptions, nil
}

func (r *Repository) UpdatePrescriptionStatus(tenantID, id, status string) error {
	query := `UPDATE prescriptions SET status=$1, updated_at=$2 WHERE id=$3 AND tenant_id=$4`
	_, err := r.db.DB.Exec(query, status, time.Now(), id, tenantID)
	return err
}

// ---- Prescription Items ----

func (r *Repository) AddPrescriptionItem(item *PrescriptionItem) error {
	item.ID = uuid.New().String()
	item.CreatedAt = time.Now()

	query := `
		INSERT INTO prescription_items (id, prescription_id, medication_id, dosage, frequency, duration, quantity, notes, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query,
		item.ID, item.PrescriptionID, item.MedicationID, item.Dosage, item.Frequency, item.Duration, item.Quantity, item.Notes, item.CreatedAt,
	)
	return err
}

func (r *Repository) ListPrescriptionItems(prescriptionID string) ([]*PrescriptionItem, error) {
	query := `
		SELECT pi.id, pi.prescription_id, pi.medication_id, COALESCE(m.name,''), COALESCE(pi.dosage,''), COALESCE(pi.frequency,''), COALESCE(pi.duration,''), pi.quantity, COALESCE(pi.notes,''), pi.created_at
		FROM prescription_items pi
		LEFT JOIN medications m ON pi.medication_id = m.id
		WHERE pi.prescription_id = $1
		ORDER BY pi.created_at ASC
	`
	rows, err := r.db.DB.Query(query, prescriptionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*PrescriptionItem
	for rows.Next() {
		item := &PrescriptionItem{}
		if err := rows.Scan(
			&item.ID, &item.PrescriptionID, &item.MedicationID, &item.MedicationName,
			&item.Dosage, &item.Frequency, &item.Duration, &item.Quantity, &item.Notes, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *Repository) DeletePrescriptionItem(id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM prescription_items WHERE id=$1`, id)
	return err
}
