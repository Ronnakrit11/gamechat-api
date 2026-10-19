package payment

import "time"

type Payment struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenantId"`
	ReferenceType string    `json:"referenceType"` // "document", "spa_billing", "treatment", "manual"
	ReferenceID   string    `json:"referenceId"`
	CustomerName  string    `json:"customerName"`
	Amount        float64   `json:"amount"`
	PaymentMethod string    `json:"paymentMethod"`
	BankAccountID string    `json:"bankAccountId"`
	BankName      string    `json:"bankName,omitempty"`
	ReceiptNumber string    `json:"receiptNumber"`
	Notes         string    `json:"notes"`
	Status        string    `json:"status"`
	PaymentDate   time.Time `json:"paymentDate"`
	CreatedBy     string    `json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
	Source        string    `json:"source"`
	Channel       string    `json:"channel"`
	SlipURL       string    `json:"slipUrl"`
}

type DailySettlement struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenantId"`
	SettlementDate  string     `json:"settlementDate"`
	CashTotal       float64    `json:"cashTotal"`
	TransferTotal   float64    `json:"transferTotal"`
	CreditCardTotal float64    `json:"creditCardTotal"`
	QRTotal         float64    `json:"qrTotal"`
	OtherTotal      float64    `json:"otherTotal"`
	GrandTotal      float64    `json:"grandTotal"`
	Notes           string     `json:"notes"`
	Status          string     `json:"status"`
	ClosedBy        string     `json:"closedBy"`
	ClosedAt        *time.Time `json:"closedAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}
