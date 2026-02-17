package document

import "time"

type DocumentType string

const (
	DocumentTypeQuotation DocumentType = "quotation"
	DocumentTypeInvoice   DocumentType = "invoice"
	DocumentTypeReceipt   DocumentType = "receipt"
)

type DocumentItem struct {
	ProductID   string  `json:"productId"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Total       float64 `json:"total"`
}

type Document struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenantId"`
	DocumentType    DocumentType   `json:"documentType"`
	DocumentNumber  string         `json:"documentNumber"`
	CustomerName    string         `json:"customerName"`
	CustomerAddress string         `json:"customerAddress"`
	CustomerPhone   string         `json:"customerPhone"`
	CustomerEmail   string         `json:"customerEmail"`
	Items           []DocumentItem `json:"items"`
	Subtotal        float64        `json:"subtotal"`
	VatRate         float64        `json:"vatRate"`
	VatAmount       float64        `json:"vatAmount"`
	Total           float64        `json:"total"`
	Notes           string         `json:"notes"`
	Status          string         `json:"status"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
}
