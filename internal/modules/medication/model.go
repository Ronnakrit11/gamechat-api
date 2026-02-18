package medication

import "time"

type Medication struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	Name        string    `json:"name"`
	GenericName string    `json:"genericName"`
	Unit        string    `json:"unit"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	MinStock    int       `json:"minStock"`
	Description string    `json:"description"`
	IsActive    bool      `json:"isActive"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Prescription struct {
	ID                string             `json:"id"`
	TenantID          string             `json:"tenantId"`
	TreatmentRecordID string             `json:"treatmentRecordId"`
	PatientID         string             `json:"patientId"`
	DoctorID          string             `json:"doctorId"`
	Status            string             `json:"status"`
	Notes             string             `json:"notes"`
	Items             []*PrescriptionItem `json:"items,omitempty"`
	PatientName       string             `json:"patientName,omitempty"`
	DoctorName        string             `json:"doctorName,omitempty"`
	CreatedAt         time.Time          `json:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt"`
}

type PrescriptionItem struct {
	ID             string    `json:"id"`
	PrescriptionID string    `json:"prescriptionId"`
	MedicationID   string    `json:"medicationId"`
	MedicationName string    `json:"medicationName,omitempty"`
	Dosage         string    `json:"dosage"`
	Frequency      string    `json:"frequency"`
	Duration       string    `json:"duration"`
	Quantity       int       `json:"quantity"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"createdAt"`
}
