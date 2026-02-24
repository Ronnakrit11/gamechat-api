package labreport

import "time"

type LabResult struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenantId"`
	VisitID      string    `json:"visitId"`
	PatientID    string    `json:"patientId"`
	TestName     string    `json:"testName"`
	TestCategory string    `json:"testCategory"`
	Result       string    `json:"result"`
	NormalRange  string    `json:"normalRange"`
	Unit         string    `json:"unit"`
	IsAbnormal   bool      `json:"isAbnormal"`
	ImageURL     string    `json:"imageUrl"`
	Notes        string    `json:"notes"`
	TestedAt     time.Time `json:"testedAt"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}
