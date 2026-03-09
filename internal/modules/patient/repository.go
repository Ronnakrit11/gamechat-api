package patient

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Compile-time check: *Repository implements PatientRepository.
var _ PatientRepository = (*Repository)(nil)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(p *Patient) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	query := `
		INSERT INTO patients (id, tenant_id, first_name, last_name, id_card, date_of_birth, gender, blood_type, address, phone, email, allergies, chronic_diseases, notes,
			hn_number, emergency_contact, emergency_phone, occupation, nationality, religion, marital_status,
			past_medical_history, past_surgical_history, family_history, social_history, current_medications,
			created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28)
	`

	_, err := r.db.DB.Exec(query,
		p.ID, p.TenantID, p.FirstName, p.LastName, p.IDCard, p.DateOfBirth, p.Gender, p.BloodType,
		p.Address, p.Phone, p.Email, p.Allergies, p.ChronicDiseases, p.Notes,
		p.HNNumber, p.EmergencyContact, p.EmergencyPhone, p.Occupation, p.Nationality, p.Religion, p.MaritalStatus,
		p.PastMedicalHistory, p.PastSurgicalHistory, p.FamilyHistory, p.SocialHistory, p.CurrentMedications,
		p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Patient, error) {
	query := `
		SELECT id, tenant_id, first_name, last_name, COALESCE(id_card, ''), date_of_birth, COALESCE(gender, ''), COALESCE(blood_type, ''),
			COALESCE(address, ''), COALESCE(phone, ''), COALESCE(email, ''), COALESCE(allergies, ''), COALESCE(chronic_diseases, ''), COALESCE(notes, ''),
			COALESCE(hn_number, ''), COALESCE(emergency_contact, ''), COALESCE(emergency_phone, ''), COALESCE(occupation, ''),
			COALESCE(nationality, ''), COALESCE(religion, ''), COALESCE(marital_status, ''),
			COALESCE(past_medical_history, ''), COALESCE(past_surgical_history, ''), COALESCE(family_history, ''),
			COALESCE(social_history, ''), COALESCE(current_medications, ''),
			created_at, updated_at
		FROM patients
		WHERE id = $1 AND tenant_id = $2
	`

	p := &Patient{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&p.ID, &p.TenantID, &p.FirstName, &p.LastName, &p.IDCard, &p.DateOfBirth, &p.Gender, &p.BloodType,
		&p.Address, &p.Phone, &p.Email, &p.Allergies, &p.ChronicDiseases, &p.Notes,
		&p.HNNumber, &p.EmergencyContact, &p.EmergencyPhone, &p.Occupation,
		&p.Nationality, &p.Religion, &p.MaritalStatus,
		&p.PastMedicalHistory, &p.PastSurgicalHistory, &p.FamilyHistory,
		&p.SocialHistory, &p.CurrentMedications,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) List(tenantID string) ([]*Patient, error) {
	query := `
		SELECT id, tenant_id, first_name, last_name, COALESCE(id_card, ''), date_of_birth, COALESCE(gender, ''), COALESCE(blood_type, ''),
			COALESCE(address, ''), COALESCE(phone, ''), COALESCE(email, ''), COALESCE(allergies, ''), COALESCE(chronic_diseases, ''), COALESCE(notes, ''),
			COALESCE(hn_number, ''), COALESCE(emergency_contact, ''), COALESCE(emergency_phone, ''), COALESCE(occupation, ''),
			COALESCE(nationality, ''), COALESCE(religion, ''), COALESCE(marital_status, ''),
			COALESCE(past_medical_history, ''), COALESCE(past_surgical_history, ''), COALESCE(family_history, ''),
			COALESCE(social_history, ''), COALESCE(current_medications, ''),
			created_at, updated_at
		FROM patients
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patients []*Patient
	for rows.Next() {
		p := &Patient{}
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.FirstName, &p.LastName, &p.IDCard, &p.DateOfBirth, &p.Gender, &p.BloodType,
			&p.Address, &p.Phone, &p.Email, &p.Allergies, &p.ChronicDiseases, &p.Notes,
			&p.HNNumber, &p.EmergencyContact, &p.EmergencyPhone, &p.Occupation,
			&p.Nationality, &p.Religion, &p.MaritalStatus,
			&p.PastMedicalHistory, &p.PastSurgicalHistory, &p.FamilyHistory,
			&p.SocialHistory, &p.CurrentMedications,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		patients = append(patients, p)
	}
	return patients, nil
}

func (r *Repository) Search(tenantID, keyword string) ([]*Patient, error) {
	query := `
		SELECT id, tenant_id, first_name, last_name, COALESCE(id_card, ''), date_of_birth, COALESCE(gender, ''), COALESCE(blood_type, ''),
			COALESCE(address, ''), COALESCE(phone, ''), COALESCE(email, ''), COALESCE(allergies, ''), COALESCE(chronic_diseases, ''), COALESCE(notes, ''),
			COALESCE(hn_number, ''), COALESCE(emergency_contact, ''), COALESCE(emergency_phone, ''), COALESCE(occupation, ''),
			COALESCE(nationality, ''), COALESCE(religion, ''), COALESCE(marital_status, ''),
			COALESCE(past_medical_history, ''), COALESCE(past_surgical_history, ''), COALESCE(family_history, ''),
			COALESCE(social_history, ''), COALESCE(current_medications, ''),
			created_at, updated_at
		FROM patients
		WHERE tenant_id = $1 AND (
			first_name ILIKE '%' || $2 || '%' OR
			last_name ILIKE '%' || $2 || '%' OR
			phone ILIKE '%' || $2 || '%' OR
			id_card ILIKE '%' || $2 || '%' OR
			hn_number ILIKE '%' || $2 || '%'
		)
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID, keyword)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patients []*Patient
	for rows.Next() {
		p := &Patient{}
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.FirstName, &p.LastName, &p.IDCard, &p.DateOfBirth, &p.Gender, &p.BloodType,
			&p.Address, &p.Phone, &p.Email, &p.Allergies, &p.ChronicDiseases, &p.Notes,
			&p.HNNumber, &p.EmergencyContact, &p.EmergencyPhone, &p.Occupation,
			&p.Nationality, &p.Religion, &p.MaritalStatus,
			&p.PastMedicalHistory, &p.PastSurgicalHistory, &p.FamilyHistory,
			&p.SocialHistory, &p.CurrentMedications,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		patients = append(patients, p)
	}
	return patients, nil
}

func (r *Repository) Update(p *Patient) error {
	p.UpdatedAt = time.Now()

	query := `
		UPDATE patients
		SET first_name = $1, last_name = $2, id_card = $3, date_of_birth = $4, gender = $5, blood_type = $6,
			address = $7, phone = $8, email = $9, allergies = $10, chronic_diseases = $11, notes = $12,
			hn_number = $13, emergency_contact = $14, emergency_phone = $15, occupation = $16,
			nationality = $17, religion = $18, marital_status = $19,
			past_medical_history = $20, past_surgical_history = $21, family_history = $22,
			social_history = $23, current_medications = $24, updated_at = $25
		WHERE id = $26 AND tenant_id = $27
	`

	_, err := r.db.DB.Exec(query,
		p.FirstName, p.LastName, p.IDCard, p.DateOfBirth, p.Gender, p.BloodType,
		p.Address, p.Phone, p.Email, p.Allergies, p.ChronicDiseases, p.Notes,
		p.HNNumber, p.EmergencyContact, p.EmergencyPhone, p.Occupation,
		p.Nationality, p.Religion, p.MaritalStatus,
		p.PastMedicalHistory, p.PastSurgicalHistory, p.FamilyHistory,
		p.SocialHistory, p.CurrentMedications, p.UpdatedAt, p.ID, p.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM patients WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) LinkConversation(patientID, conversationID string) error {
	query := `
		INSERT INTO patient_conversations (patient_id, conversation_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`
	_, err := r.db.DB.Exec(query, patientID, conversationID)
	return err
}

func (r *Repository) UnlinkConversation(patientID, conversationID string) error {
	query := `DELETE FROM patient_conversations WHERE patient_id = $1 AND conversation_id = $2`
	_, err := r.db.DB.Exec(query, patientID, conversationID)
	return err
}

func (r *Repository) GetByConversation(conversationID string) (*Patient, error) {
	query := `
		SELECT p.id, p.tenant_id, p.first_name, p.last_name, COALESCE(p.id_card, ''), p.date_of_birth, COALESCE(p.gender, ''), COALESCE(p.blood_type, ''),
			COALESCE(p.address, ''), COALESCE(p.phone, ''), COALESCE(p.email, ''), COALESCE(p.allergies, ''), COALESCE(p.chronic_diseases, ''), COALESCE(p.notes, ''),
			COALESCE(p.hn_number, ''), COALESCE(p.emergency_contact, ''), COALESCE(p.emergency_phone, ''), COALESCE(p.occupation, ''),
			COALESCE(p.nationality, ''), COALESCE(p.religion, ''), COALESCE(p.marital_status, ''),
			COALESCE(p.past_medical_history, ''), COALESCE(p.past_surgical_history, ''), COALESCE(p.family_history, ''),
			COALESCE(p.social_history, ''), COALESCE(p.current_medications, ''),
			p.created_at, p.updated_at
		FROM patients p
		JOIN patient_conversations pc ON p.id = pc.patient_id
		WHERE pc.conversation_id = $1
		LIMIT 1
	`

	p := &Patient{}
	err := r.db.DB.QueryRow(query, conversationID).Scan(
		&p.ID, &p.TenantID, &p.FirstName, &p.LastName, &p.IDCard, &p.DateOfBirth, &p.Gender, &p.BloodType,
		&p.Address, &p.Phone, &p.Email, &p.Allergies, &p.ChronicDiseases, &p.Notes,
		&p.HNNumber, &p.EmergencyContact, &p.EmergencyPhone, &p.Occupation,
		&p.Nationality, &p.Religion, &p.MaritalStatus,
		&p.PastMedicalHistory, &p.PastSurgicalHistory, &p.FamilyHistory,
		&p.SocialHistory, &p.CurrentMedications,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}
