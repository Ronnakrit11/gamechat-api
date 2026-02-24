package carpart

import "time"

type CarPart struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenantId"`
	SKU          string    `json:"sku"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	Description  string    `json:"description"`
	CostPrice    float64   `json:"costPrice"`
	SellingPrice float64   `json:"sellingPrice"`
	CurrentStock float64   `json:"currentStock"`
	MinStock     float64   `json:"minStock"`
	Unit         string    `json:"unit"`
	ImageURL     string    `json:"imageUrl"`
	IsActive     bool      `json:"isActive"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}
