package allergyalert

import "time"

type AllergyAlert struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	PatientID string    `json:"patientId"`
	AlertType string    `json:"alertType"`
	Name      string    `json:"name"`
	Severity  string    `json:"severity"`
	Reaction  string    `json:"reaction"`
	Notes     string    `json:"notes"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
