package spabilling

import "time"

type SpaBilling struct {
	ID             string        `json:"id"`
	TenantID       string        `json:"tenantId"`
	BranchID       string        `json:"branchId"`
	BookingID      string        `json:"bookingId"`
	CustomerName   string        `json:"customerName"`
	ReceiptNumber  string        `json:"receiptNumber"`
	Subtotal       float64       `json:"subtotal"`
	DiscountAmount float64       `json:"discountAmount"`
	DiscountNote   string        `json:"discountNote"`
	VatRate        float64       `json:"vatRate"`
	VatAmount      float64       `json:"vatAmount"`
	Total          float64       `json:"total"`
	PaymentMethod  string        `json:"paymentMethod"`
	Status         string        `json:"status"`
	Notes          string        `json:"notes"`
	Items          []BillingItem `json:"items,omitempty"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`
}

type BillingItem struct {
	ID        string    `json:"id"`
	BillingID string    `json:"billingId"`
	Name      string    `json:"name"`
	Quantity  float64   `json:"quantity"`
	UnitPrice float64   `json:"unitPrice"`
	Total     float64   `json:"total"`
	CreatedAt time.Time `json:"createdAt"`
}
