package spamembership

import "time"

type Membership struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	Name            string    `json:"name"`
	Tier            string    `json:"tier"`
	DiscountPercent float64   `json:"discountPercent"`
	Description     string    `json:"description"`
	IsActive        bool      `json:"isActive"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type MemberPackage struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenantId"`
	BranchID          string     `json:"branchId"`
	CustomerName      string     `json:"customerName"`
	CustomerPhone     string     `json:"customerPhone"`
	ConversationID    string     `json:"conversationId"`
	MembershipID      string     `json:"membershipId"`
	PackageName       string     `json:"packageName"`
	PackageType       string     `json:"packageType"`
	TotalCredits      float64    `json:"totalCredits"`
	UsedCredits       float64    `json:"usedCredits"`
	RemainingCredits  float64    `json:"remainingCredits"`
	TotalSessions     int        `json:"totalSessions"`
	UsedSessions      int        `json:"usedSessions"`
	RemainingSessions int        `json:"remainingSessions"`
	Price             float64    `json:"price"`
	ExpiresAt         *time.Time `json:"expiresAt"`
	Status            string     `json:"status"`
	MembershipName    string     `json:"membershipName,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

type PackageUsage struct {
	ID           string    `json:"id"`
	PackageID    string    `json:"packageId"`
	BookingID    string    `json:"bookingId"`
	Amount       float64   `json:"amount"`
	SessionsUsed int       `json:"sessionsUsed"`
	Note         string    `json:"note"`
	CreatedAt    time.Time `json:"createdAt"`
}
