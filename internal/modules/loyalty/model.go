package loyalty

import "time"

type PointTransaction struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenantId"`
	CustomerID    string    `json:"customerId"`
	CustomerName  string    `json:"customerName,omitempty"`
	Type          string    `json:"type"` // earn, redeem, adjust, expire
	Points        int       `json:"points"`
	BalanceAfter  int       `json:"balanceAfter"`
	ReferenceType string    `json:"referenceType"`
	ReferenceID   string    `json:"referenceId"`
	Description   string    `json:"description"`
	CreatedBy     string    `json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Tier struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenantId"`
	Name             string    `json:"name"`
	MinPoints        int       `json:"minPoints"`
	DiscountPercent  float64   `json:"discountPercent"`
	PointsMultiplier float64   `json:"pointsMultiplier"`
	Color            string    `json:"color"`
	Benefits         string    `json:"benefits"`
	SortOrder        int       `json:"sortOrder"`
	MemberCount      int       `json:"memberCount,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}
