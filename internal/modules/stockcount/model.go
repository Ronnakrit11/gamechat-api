package stockcount

import "time"

type StockCount struct {
	ID          string           `json:"id"`
	TenantID    string           `json:"tenantId"`
	CountNumber string           `json:"countNumber"`
	CountDate   string           `json:"countDate"`
	Status      string           `json:"status"` // draft, in_progress, completed, cancelled
	Notes       string           `json:"notes"`
	CreatedBy   string           `json:"createdBy"`
	CompletedBy string           `json:"completedBy"`
	CompletedAt *time.Time       `json:"completedAt"`
	CreatedAt   time.Time        `json:"createdAt"`
	UpdatedAt   time.Time        `json:"updatedAt"`
	Items       []StockCountItem `json:"items,omitempty"`
}

type StockCountItem struct {
	ID           string  `json:"id"`
	StockCountID string  `json:"stockCountId"`
	ItemID       string  `json:"itemId"`
	ItemName     string  `json:"itemName,omitempty"`
	ItemSKU      string  `json:"itemSku,omitempty"`
	ItemUnit     string  `json:"itemUnit,omitempty"`
	SystemStock  float64 `json:"systemStock"`
	ActualStock  float64 `json:"actualStock"`
	Difference   float64 `json:"difference"`
	Notes        string  `json:"notes"`
}
