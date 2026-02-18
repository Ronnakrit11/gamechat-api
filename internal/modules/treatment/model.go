package treatment

import "time"

type TreatmentRecord struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	PatientID       string    `json:"patientId"`
	DoctorID        string    `json:"doctorId"`
	AppointmentID   string    `json:"appointmentId"`
	ChiefComplaint  string    `json:"chiefComplaint"`
	PresentIllness  string    `json:"presentIllness"`
	VitalBP         string    `json:"vitalBp"`
	VitalHR         int       `json:"vitalHr"`
	VitalTemp       float64   `json:"vitalTemp"`
	VitalRR         int       `json:"vitalRr"`
	VitalWeight     float64   `json:"vitalWeight"`
	VitalHeight     float64   `json:"vitalHeight"`
	Diagnosis       string    `json:"diagnosis"`
	ICD10Code       string    `json:"icd10Code"`
	TreatmentPlan   string    `json:"treatmentPlan"`
	ProceduresDone  string    `json:"proceduresDone"`
	Notes           string    `json:"notes"`
	PatientName     string    `json:"patientName,omitempty"`
	DoctorName      string    `json:"doctorName,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type TreatmentImage struct {
	ID                string    `json:"id"`
	TreatmentRecordID string    `json:"treatmentRecordId"`
	ImageURL          string    `json:"imageUrl"`
	ImageType         string    `json:"imageType"`
	Caption           string    `json:"caption"`
	CreatedAt         time.Time `json:"createdAt"`
}
