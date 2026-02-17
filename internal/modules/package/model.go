package pkg

import "time"

type Package struct {
	ID                   string    `json:"id"`
	TenantID             string    `json:"tenantId"`
	Name                 string    `json:"name"`
	Description          string    `json:"description"`
	DurationDays         int       `json:"durationDays"`
	MaxLineAccounts      int       `json:"maxLineAccounts"`
	MaxWhatsAppAccounts  int       `json:"maxWhatsappAccounts"`
	MaxFacebookPages     int       `json:"maxFacebookPages"`
	MaxTelegramAccounts  int       `json:"maxTelegramAccounts"`
	MaxInstagramAccounts int       `json:"maxInstagramAccounts"`
	IsActive             bool      `json:"isActive"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}
