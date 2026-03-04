package referral

import "time"

type Referral struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenantId"`
	PatientID        string    `json:"patientId"`
	DoctorID         string    `json:"doctorId"`
	VisitID          string    `json:"visitId"`
	ReferralNumber   string    `json:"referralNumber"`
	PatientName      string    `json:"patientName"`
	PatientAge       int       `json:"patientAge"`
	PatientGender    string    `json:"patientGender"`
	PatientAddress   string    `json:"patientAddress"`
	PatientPhone     string    `json:"patientPhone"`
	InsuranceInfo    string    `json:"insuranceInfo"`
	ReferToHospital  string    `json:"referToHospital"`
	ChiefComplaint   string    `json:"chiefComplaint"`
	PresentIllness   string    `json:"presentIllness"`
	ChronicDiseases  string    `json:"chronicDiseases"`
	Allergies        string    `json:"allergies"`
	KeyFindings      string    `json:"keyFindings"`
	TreatmentGiven   string    `json:"treatmentGiven"`
	ReferralReason   string    `json:"referralReason"`
	Attachments      string    `json:"attachments"`
	DoctorName       string    `json:"doctorName"`
	DoctorLicenseNo  string    `json:"doctorLicenseNo"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}
