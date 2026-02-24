package clinicservice

import "time"

type ClinicService struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	ClinicID        string    `json:"clinicId"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	Category        string    `json:"category"`
	Price           float64   `json:"price"`
	DoctorFee       float64   `json:"doctorFee"`
	DoctorFeeType   string    `json:"doctorFeeType"`
	DurationMinutes int       `json:"durationMinutes"`
	IsActive        bool      `json:"isActive"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
