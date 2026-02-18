package customer

import "time"

type Customer struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenantId"`
	Code           string     `json:"code"`
	FirstName      string     `json:"firstName"`
	LastName       string     `json:"lastName"`
	Email          string     `json:"email"`
	Phone          string     `json:"phone"`
	LineID         string     `json:"lineId"`
	Gender         string     `json:"gender"`
	DateOfBirth    string     `json:"dateOfBirth"`
	Address        string     `json:"address"`
	AvatarURL      string     `json:"avatarUrl"`
	SegmentID      string     `json:"segmentId"`
	SegmentName    string     `json:"segmentName,omitempty"`
	Tags           []string   `json:"tags"`
	Source         string     `json:"source"`
	PatientID      string     `json:"patientId"`
	SpaCustomerID  string     `json:"spaCustomerId"`
	ConversationID string     `json:"conversationId"`
	LoyaltyPoints  int        `json:"loyaltyPoints"`
	LoyaltyTier    string     `json:"loyaltyTier"`
	TotalSpent     float64    `json:"totalSpent"`
	TotalVisits    int        `json:"totalVisits"`
	LastVisitAt    *time.Time `json:"lastVisitAt"`
	FirstVisitAt   *time.Time `json:"firstVisitAt"`
	LifetimeValue  float64    `json:"lifetimeValue"`
	AvgOrderValue  float64    `json:"avgOrderValue"`
	Notes          string     `json:"notes"`
	IsActive       bool       `json:"isActive"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

type Segment struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Color       string    `json:"color"`
	IsActive    bool      `json:"isActive"`
	Count       int       `json:"count,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Activity struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenantId"`
	CustomerID    string    `json:"customerId"`
	CustomerName  string    `json:"customerName,omitempty"`
	Type          string    `json:"type"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	ReferenceType string    `json:"referenceType"`
	ReferenceID   string    `json:"referenceId"`
	Amount        float64   `json:"amount"`
	CreatedBy     string    `json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
}

type DashboardStats struct {
	TotalCustomers   int        `json:"totalCustomers"`
	NewThisMonth     int        `json:"newThisMonth"`
	ActiveThisMonth  int        `json:"activeThisMonth"`
	TotalRevenue     float64    `json:"totalRevenue"`
	AvgLifetimeValue float64    `json:"avgLifetimeValue"`
	TopCustomers     []Customer `json:"topCustomers"`
	SegmentBreakdown []Segment  `json:"segmentBreakdown"`
	RecentActivities []Activity `json:"recentActivities"`
	TierBreakdown    []TierCount `json:"tierBreakdown"`
}

type TierCount struct {
	Tier  string `json:"tier"`
	Count int    `json:"count"`
}
