package inventory

import "time"

type Category struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ParentID    string    `json:"parentId"`
	IsActive    bool      `json:"isActive"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Item struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenantId"`
	CategoryID   string    `json:"categoryId"`
	CategoryName string    `json:"categoryName,omitempty"`
	SKU          string    `json:"sku"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Unit         string    `json:"unit"`
	CostPrice    float64   `json:"costPrice"`
	SellingPrice float64   `json:"sellingPrice"`
	CurrentStock float64   `json:"currentStock"`
	MinStock     float64   `json:"minStock"`
	MaxStock     float64   `json:"maxStock"`
	Location     string    `json:"location"`
	Barcode      string    `json:"barcode"`
	ImageURL     string    `json:"imageUrl"`
	IsActive     bool      `json:"isActive"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type LowStockItem struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	SKU          string  `json:"sku"`
	Unit         string  `json:"unit"`
	CurrentStock float64 `json:"currentStock"`
	MinStock     float64 `json:"minStock"`
	CategoryName string  `json:"categoryName"`
}

type DashboardStats struct {
	TotalItems      int            `json:"totalItems"`
	TotalValue      float64        `json:"totalValue"`
	LowStockCount   int            `json:"lowStockCount"`
	OutOfStockCount int            `json:"outOfStockCount"`
	TotalStockIn    float64        `json:"totalStockIn"`
	TotalStockOut   float64        `json:"totalStockOut"`
	LowStockItems   []LowStockItem `json:"lowStockItems"`
	TopMovingItems  []TopMoving    `json:"topMovingItems"`
}

type TopMoving struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	SKU      string  `json:"sku"`
	Unit     string  `json:"unit"`
	Quantity float64 `json:"quantity"`
}
