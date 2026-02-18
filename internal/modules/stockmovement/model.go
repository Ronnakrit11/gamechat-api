package stockmovement

import "time"

type Movement struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenantId"`
	ItemID        string    `json:"itemId"`
	ItemName      string    `json:"itemName,omitempty"`
	ItemSKU       string    `json:"itemSku,omitempty"`
	ItemUnit      string    `json:"itemUnit,omitempty"`
	Type          string    `json:"type"` // "in", "out", "adjustment"
	Quantity      float64   `json:"quantity"`
	UnitCost      float64   `json:"unitCost"`
	TotalCost     float64   `json:"totalCost"`
	ReferenceType string    `json:"referenceType"`
	ReferenceID   string    `json:"referenceId"`
	LotNumber     string    `json:"lotNumber"`
	ExpiryDate    string    `json:"expiryDate"`
	Supplier      string    `json:"supplier"`
	Reason        string    `json:"reason"`
	Notes         string    `json:"notes"`
	StockBefore   float64   `json:"stockBefore"`
	StockAfter    float64   `json:"stockAfter"`
	CreatedBy     string    `json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
}
