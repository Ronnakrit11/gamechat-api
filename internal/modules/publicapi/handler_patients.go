package publicapi

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListPatients GET /api/v1/patients
func (h *Handler) ListPatients(c *fiber.Ctx) error {
	tid := getTenantID(c)
	limit, offset := getPagination(c)

	rows, err := h.db.DB.Query(`
		SELECT id, tenant_id, first_name, last_name, COALESCE(id_card,''), COALESCE(date_of_birth,''), COALESCE(gender,''), COALESCE(blood_type,''),
			COALESCE(address,''), COALESCE(phone,''), COALESCE(email,''), COALESCE(hn_number,''), created_at, updated_at
		FROM patients WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, tid, limit, offset)
	if err != nil {
		return respondServerError(c, err.Error())
	}
	defer rows.Close()

	var items []fiber.Map
	for rows.Next() {
		var id, tenantID, fn, ln, idCard, dob, gender, bt, addr, phone, email, hn string
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &tenantID, &fn, &ln, &idCard, &dob, &gender, &bt, &addr, &phone, &email, &hn, &createdAt, &updatedAt); err != nil {
			continue
		}
		items = append(items, fiber.Map{
			"id": id, "tenantId": tenantID, "firstName": fn, "lastName": ln, "idCard": idCard,
			"dateOfBirth": dob, "gender": gender, "bloodType": bt, "address": addr,
			"phone": phone, "email": email, "hnNumber": hn, "createdAt": createdAt, "updatedAt": updatedAt,
		})
	}
	if items == nil {
		items = []fiber.Map{}
	}

	var total int
	h.db.DB.QueryRow(`SELECT COUNT(*) FROM patients WHERE tenant_id=$1`, tid).Scan(&total)

	return respondList(c, items, total, limit, offset)
}

// GetPatient GET /api/v1/patients/:id
func (h *Handler) GetPatient(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")

	var p struct {
		ID, TenantID, FirstName, LastName, IDCard, DOB, Gender, BloodType, Address, Phone, Email, HN string
		Allergies, ChronicDiseases, Notes                                                             string
		CreatedAt, UpdatedAt                                                                          time.Time
	}
	err := h.db.DB.QueryRow(`
		SELECT id, tenant_id, first_name, last_name, COALESCE(id_card,''), COALESCE(date_of_birth,''), COALESCE(gender,''), COALESCE(blood_type,''),
			COALESCE(address,''), COALESCE(phone,''), COALESCE(email,''), COALESCE(hn_number,''),
			COALESCE(allergies,''), COALESCE(chronic_diseases,''), COALESCE(notes,''), created_at, updated_at
		FROM patients WHERE id=$1 AND tenant_id=$2`, id, tid).Scan(
		&p.ID, &p.TenantID, &p.FirstName, &p.LastName, &p.IDCard, &p.DOB, &p.Gender, &p.BloodType,
		&p.Address, &p.Phone, &p.Email, &p.HN, &p.Allergies, &p.ChronicDiseases, &p.Notes, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return respondNotFound(c, "Patient not found")
	}
	return respondOK(c, fiber.Map{
		"id": p.ID, "tenantId": p.TenantID, "firstName": p.FirstName, "lastName": p.LastName,
		"idCard": p.IDCard, "dateOfBirth": p.DOB, "gender": p.Gender, "bloodType": p.BloodType,
		"address": p.Address, "phone": p.Phone, "email": p.Email, "hnNumber": p.HN,
		"allergies": p.Allergies, "chronicDiseases": p.ChronicDiseases, "notes": p.Notes,
		"createdAt": p.CreatedAt, "updatedAt": p.UpdatedAt,
	})
}

// CreatePatient POST /api/v1/patients
func (h *Handler) CreatePatient(c *fiber.Ctx) error {
	tid := getTenantID(c)
	var req struct {
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		IDCard    string `json:"idCard"`
		DOB       string `json:"dateOfBirth"`
		Gender    string `json:"gender"`
		BloodType string `json:"bloodType"`
		Address   string `json:"address"`
		Phone     string `json:"phone"`
		Email     string `json:"email"`
		HNNumber  string `json:"hnNumber"`
		Notes     string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}
	if req.FirstName == "" {
		return respondBadRequest(c, "firstName is required")
	}

	id := uuid.New().String()
	now := time.Now()
	_, err := h.db.DB.Exec(`
		INSERT INTO patients (id, tenant_id, first_name, last_name, id_card, date_of_birth, gender, blood_type, address, phone, email, hn_number, allergies, chronic_diseases, notes, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,'','','',$13,$14)`,
		id, tid, req.FirstName, req.LastName, req.IDCard, req.DOB, req.Gender, req.BloodType, req.Address, req.Phone, req.Email, req.HNNumber, now, now)
	if err != nil {
		return respondServerError(c, "Failed to create patient: "+err.Error())
	}
	return respondCreated(c, fiber.Map{"id": id, "firstName": req.FirstName, "lastName": req.LastName, "hnNumber": req.HNNumber, "createdAt": now})
}

// UpdatePatient PUT /api/v1/patients/:id
func (h *Handler) UpdatePatient(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	var req struct {
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		IDCard    string `json:"idCard"`
		DOB       string `json:"dateOfBirth"`
		Gender    string `json:"gender"`
		BloodType string `json:"bloodType"`
		Address   string `json:"address"`
		Phone     string `json:"phone"`
		Email     string `json:"email"`
		HNNumber  string `json:"hnNumber"`
		Notes     string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return respondBadRequest(c, "Invalid JSON body")
	}

	res, err := h.db.DB.Exec(`
		UPDATE patients SET first_name=$1, last_name=$2, id_card=$3, date_of_birth=$4, gender=$5, blood_type=$6,
		address=$7, phone=$8, email=$9, hn_number=$10, notes=$11, updated_at=$12
		WHERE id=$13 AND tenant_id=$14`,
		req.FirstName, req.LastName, req.IDCard, req.DOB, req.Gender, req.BloodType,
		req.Address, req.Phone, req.Email, req.HNNumber, req.Notes, time.Now(), id, tid)
	if err != nil {
		return respondServerError(c, "Failed to update: "+err.Error())
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return respondNotFound(c, "Patient not found")
	}
	return respondOK(c, fiber.Map{"id": id, "updated": true})
}

// DeletePatient DELETE /api/v1/patients/:id
func (h *Handler) DeletePatient(c *fiber.Ctx) error {
	tid := getTenantID(c)
	id := c.Params("id")
	h.db.DB.Exec(`DELETE FROM patients WHERE id=$1 AND tenant_id=$2`, id, tid)
	return respondDeleted(c)
}
