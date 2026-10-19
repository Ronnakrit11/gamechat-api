package opdvisit

import "time"

type OPDVisit struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenantId"`
	PatientID      string    `json:"patientId"`
	DoctorID       string    `json:"doctorId"`
	AppointmentID  string    `json:"appointmentId"`
	VisitNumber    string    `json:"visitNumber"`
	VisitDate      string    `json:"visitDate"`
	VisitType      string    `json:"visitType"`
	ChiefComplaint string    `json:"chiefComplaint"`
	PresentIllness string    `json:"presentIllness"`
	PhysicalExam   string    `json:"physicalExam"`
	VitalBP        string    `json:"vitalBp"`
	VitalHR        int       `json:"vitalHr"`
	VitalTemp      float64   `json:"vitalTemp"`
	VitalRR        int       `json:"vitalRr"`
	VitalSpO2      float64   `json:"vitalSpO2"`
	VitalWeight    float64   `json:"vitalWeight"`
	VitalHeight    float64   `json:"vitalHeight"`
	VitalBMI       float64   `json:"vitalBmi"`
	Diagnosis      string    `json:"diagnosis"`
	ICD10Code      string    `json:"icd10Code"`
	TreatmentPlan  string    `json:"treatmentPlan"`
	ProceduresDone string    `json:"proceduresDone"`
	DoctorFee      float64   `json:"doctorFee"`
	DoctorFeeAuto  bool      `json:"doctorFeeAuto"`
	Status         string    `json:"status"`
	Notes          string    `json:"notes"`
	CreatedBy      string    `json:"createdBy"`
	PatientName    string    `json:"patientName,omitempty"`
	DoctorName     string    `json:"doctorName,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type OPDVisitService struct {
	ID            string    `json:"id"`
	VisitID       string    `json:"visitId"`
	ServiceID     string    `json:"serviceId"`
	ServiceName   string    `json:"serviceName"`
	Price         float64   `json:"price"`
	DoctorFee     float64   `json:"doctorFee"`
	DoctorFeeType string    `json:"doctorFeeType"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"createdAt"`
}

// PaymentInfo describes how the patient paid when a visit is closed.
type PaymentInfo struct {
	Method        string
	BankAccountID string
	CreatedBy     string
}
