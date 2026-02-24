package carbooking

import "time"

type CarBooking struct {
	ID            string     `json:"id"`
	TenantID      string     `json:"tenantId"`
	CarID         string     `json:"carId"`
	CarName       string     `json:"carName,omitempty"`
	CustomerID    string     `json:"customerId"`
	CustomerName  string     `json:"customerName,omitempty"`
	BookingNumber string     `json:"bookingNumber"`
	Deposit       float64    `json:"deposit"`
	TotalPrice    float64    `json:"totalPrice"`
	PickupDate    *time.Time `json:"pickupDate"`
	Status        string     `json:"status"`
	Notes         string     `json:"notes"`
	CreatedBy     string     `json:"createdBy"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type ServiceJob struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenantId"`
	CarID          string     `json:"carId"`
	CarName        string     `json:"carName,omitempty"`
	CustomerID     string     `json:"customerId"`
	CustomerName   string     `json:"customerName,omitempty"`
	JobNumber      string     `json:"jobNumber"`
	JobType        string     `json:"jobType"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	ExternalPlate  string     `json:"externalPlate"`
	ExternalBrand  string     `json:"externalBrand"`
	ExternalModel  string     `json:"externalModel"`
	EstimatedPrice float64    `json:"estimatedPrice"`
	ActualPrice    float64    `json:"actualPrice"`
	Status         string     `json:"status"`
	StartedAt      *time.Time `json:"startedAt"`
	CompletedAt    *time.Time `json:"completedAt"`
	Notes          string     `json:"notes"`
	CreatedBy      string     `json:"createdBy"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	Items          []ServiceJobItem `json:"items,omitempty"`
	Logs           []ServiceJobLog  `json:"logs,omitempty"`
}

type ServiceJobItem struct {
	ID         string  `json:"id"`
	JobID      string  `json:"jobId"`
	PartID     string  `json:"partId"`
	PartName   string  `json:"partName"`
	Quantity   float64 `json:"quantity"`
	UnitPrice  float64 `json:"unitPrice"`
	TotalPrice float64 `json:"totalPrice"`
	IsLabor    bool    `json:"isLabor"`
}

type ServiceJobLog struct {
	ID        string    `json:"id"`
	JobID     string    `json:"jobId"`
	Status    string    `json:"status"`
	Note      string    `json:"note"`
	CreatedBy string    `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`
}

type CarDashboard struct {
	TotalCars       int     `json:"totalCars"`
	AvailableCars   int     `json:"availableCars"`
	ReservedCars    int     `json:"reservedCars"`
	SoldCars        int     `json:"soldCars"`
	ServiceCars     int     `json:"serviceCars"`
	PendingBookings int     `json:"pendingBookings"`
	ActiveJobs      int     `json:"activeJobs"`
	TotalPartsValue float64 `json:"totalPartsValue"`
	LowStockParts   int     `json:"lowStockParts"`
	TotalCustomers  int     `json:"totalCustomers"`
}
