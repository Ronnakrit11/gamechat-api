package car

import "time"

type Car struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenantId"`
	ShowroomID   string    `json:"showroomId"`
	ShowroomName string    `json:"showroomName,omitempty"`
	Brand        string    `json:"brand"`
	Model        string    `json:"model"`
	Year         int       `json:"year"`
	Color        string    `json:"color"`
	LicensePlate string    `json:"licensePlate"`
	VIN          string    `json:"vin"`
	Mileage      int       `json:"mileage"`
	EngineSize   string    `json:"engineSize"`
	FuelType     string    `json:"fuelType"`
	Transmission string    `json:"transmission"`
	CostPrice    float64   `json:"costPrice"`
	SellingPrice float64   `json:"sellingPrice"`
	Status       string    `json:"status"`
	ImageURL     string    `json:"imageUrl"`
	Description  string    `json:"description"`
	Notes        string    `json:"notes"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}
