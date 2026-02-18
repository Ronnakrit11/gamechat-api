package treatment

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type BillingItem struct {
	Name      string  `json:"name"`
	Quantity  float64 `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	Total     float64 `json:"total"`
}

type BillingInvoice struct {
	ID              string        `json:"id"`
	TenantID        string        `json:"tenantId"`
	TreatmentID     string        `json:"treatmentId"`
	PatientName     string        `json:"patientName"`
	DoctorName      string        `json:"doctorName"`
	DocumentNumber  string        `json:"documentNumber"`
	Items           []BillingItem `json:"items"`
	Subtotal        float64       `json:"subtotal"`
	VatRate         float64       `json:"vatRate"`
	VatAmount       float64       `json:"vatAmount"`
	Total           float64       `json:"total"`
	Notes           string        `json:"notes"`
	Status          string        `json:"status"`
	CreatedAt       time.Time     `json:"createdAt"`
}

type BillingService struct {
	db *storage.Postgres
}

func NewBillingService(db *storage.Postgres) *BillingService {
	return &BillingService{db: db}
}

// GenerateInvoice creates an invoice document from a treatment record and its prescriptions
func (bs *BillingService) GenerateInvoice(tenantID, treatmentID string, vatRate float64) (*BillingInvoice, error) {
	// Get treatment record
	var patientName, doctorName, diagnosis string
	err := bs.db.DB.QueryRow(`
		SELECT COALESCE(p.first_name || ' ' || p.last_name, ''),
			   COALESCE(d.name, ''),
			   COALESCE(tr.diagnosis, '')
		FROM treatment_records tr
		LEFT JOIN patients p ON tr.patient_id = p.id
		LEFT JOIN doctors d ON tr.doctor_id = d.id
		WHERE tr.id = $1 AND tr.tenant_id = $2
	`, treatmentID, tenantID).Scan(&patientName, &doctorName, &diagnosis)
	if err != nil {
		return nil, fmt.Errorf("treatment record not found: %w", err)
	}

	var items []BillingItem

	// Get clinic services from appointment if linked
	rows, err := bs.db.DB.Query(`
		SELECT COALESCE(cs.name, 'บริการ'), 1, COALESCE(cs.price, 0)
		FROM treatment_records tr
		JOIN appointments a ON tr.appointment_id = a.id
		JOIN clinic_services cs ON a.service_id = cs.id
		WHERE tr.id = $1 AND tr.tenant_id = $2
	`, treatmentID, tenantID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item BillingItem
			if err := rows.Scan(&item.Name, &item.Quantity, &item.UnitPrice); err == nil {
				item.Total = item.Quantity * item.UnitPrice
				items = append(items, item)
			}
		}
	}

	// Get prescription items (medications)
	medRows, err := bs.db.DB.Query(`
		SELECT COALESCE(m.name, 'ยา'), pi.quantity, COALESCE(m.price, 0)
		FROM prescriptions pr
		JOIN prescription_items pi ON pr.id = pi.prescription_id
		JOIN medications m ON pi.medication_id = m.id
		WHERE pr.treatment_record_id = $1 AND pr.tenant_id = $2
	`, treatmentID, tenantID)
	if err == nil {
		defer medRows.Close()
		for medRows.Next() {
			var name string
			var qty float64
			var price float64
			if err := medRows.Scan(&name, &qty, &price); err == nil {
				items = append(items, BillingItem{
					Name:      name,
					Quantity:  qty,
					UnitPrice: price,
					Total:     qty * price,
				})
			}
		}
	}

	// Calculate totals
	var subtotal float64
	for _, item := range items {
		subtotal += item.Total
	}

	vatAmount := subtotal * vatRate / 100
	total := subtotal + vatAmount

	// Generate document number
	now := time.Now()
	dateStr := now.Format("20060102")
	var count int
	bs.db.DB.QueryRow(`
		SELECT COUNT(*) FROM documents
		WHERE tenant_id = $1 AND document_number LIKE $2
	`, tenantID, "INV-"+dateStr+"%").Scan(&count)

	docNumber := fmt.Sprintf("INV-%s-%03d", dateStr, count+1)

	// Create document record
	docID := uuid.New().String()
	itemsJSON, _ := json.Marshal(items)

	_, err = bs.db.DB.Exec(`
		INSERT INTO documents (id, tenant_id, document_type, document_number, customer_name,
			customer_address, customer_phone, customer_email, items, subtotal, vat_rate, vat_amount,
			total, notes, status, created_at, updated_at)
		VALUES ($1, $2, 'invoice', $3, $4, '', '', '', $5, $6, $7, $8, $9, $10, 'draft', $11, $11)
	`, docID, tenantID, docNumber, patientName, string(itemsJSON),
		subtotal, vatRate, vatAmount, total,
		fmt.Sprintf("ใบแจ้งหนี้จากการรักษา: %s", diagnosis), now)
	if err != nil {
		return nil, fmt.Errorf("failed to create invoice: %w", err)
	}

	return &BillingInvoice{
		ID:             docID,
		TenantID:       tenantID,
		TreatmentID:    treatmentID,
		PatientName:    patientName,
		DoctorName:     doctorName,
		DocumentNumber: docNumber,
		Items:          items,
		Subtotal:       subtotal,
		VatRate:        vatRate,
		VatAmount:      vatAmount,
		Total:          total,
		Status:         "draft",
		CreatedAt:      now,
	}, nil
}
