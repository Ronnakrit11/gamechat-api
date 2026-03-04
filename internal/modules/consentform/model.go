package consentform

import "time"

type ConsentForm struct {
	ID                 string    `json:"id"`
	TenantID           string    `json:"tenantId"`
	PatientID          string    `json:"patientId"`
	DoctorID           string    `json:"doctorId"`
	VisitID            string    `json:"visitId"`
	PatientName        string    `json:"patientName"`
	ConsentDate        string    `json:"consentDate"`
	ProcedureName      string    `json:"procedureName"`
	ProcedureObjective string    `json:"procedureObjective"`
	Risks              string    `json:"risks"`
	Alternatives       string    `json:"alternatives"`
	AfterCare          string    `json:"afterCare"`
	IsConsented        bool      `json:"isConsented"`
	DeclineReason      string    `json:"declineReason"`
	DoctorName         string    `json:"doctorName"`
	DoctorLicenseNo    string    `json:"doctorLicenseNo"`
	WitnessName        string    `json:"witnessName"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}
