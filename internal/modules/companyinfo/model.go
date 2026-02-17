package companyinfo

import "time"

type CompanyInfo struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	CompanyName string    `json:"companyName"`
	Address     string    `json:"address"`
	TaxID       string    `json:"taxId"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	LogoURL     string    `json:"logoUrl"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
