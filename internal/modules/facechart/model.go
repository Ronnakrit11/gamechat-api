package facechart

import "time"

type FaceChart struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	VisitID         string    `json:"visitId"`
	PatientID       string    `json:"patientId"`
	TemplateType    string    `json:"templateType"`
	AnnotationsJSON string    `json:"annotationsJson"`
	ImageURL        string    `json:"imageUrl"`
	Notes           string    `json:"notes"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
