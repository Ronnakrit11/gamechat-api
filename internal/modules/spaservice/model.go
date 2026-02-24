package spaservice

import "time"

type SpaService struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	BranchID        string    `json:"branchId"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	Category        string    `json:"category"`
	Price           float64   `json:"price"`
	DurationMinutes int       `json:"durationMinutes"`
	ImageURL        string    `json:"imageUrl"`
	IsActive        bool      `json:"isActive"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
