package examinationroom

import "time"

type ExaminationRoom struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	ClinicID    string    `json:"clinicId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Floor       string    `json:"floor"`
	IsActive    bool      `json:"isActive"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
