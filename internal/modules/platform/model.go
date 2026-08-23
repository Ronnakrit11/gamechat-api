package platform

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type Package struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	DurationDays   int       `json:"durationDays"`
	Modules        []string  `json:"modules"`
	IsActive       bool      `json:"isActive"`
	IsDefaultTrial bool      `json:"isDefaultTrial"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// Account is a users-table row shown in the platform owner's cross-tenant
// account list, enriched with tenant + assigned platform package info.
type Account struct {
	ID                       string     `json:"id"`
	Email                    string     `json:"email"`
	Name                     string     `json:"name"`
	Role                     string     `json:"role"`
	TenantID                 string     `json:"tenantId"`
	TenantName               string     `json:"tenantName"`
	IsPrimaryOwner           bool       `json:"isPrimaryOwner"`
	PlatformPackageID        string     `json:"platformPackageId"`
	PlatformPackageName      string     `json:"platformPackageName"`
	PlatformPackageExpiresAt *time.Time `json:"platformPackageExpiresAt"`
	CreatedAt                time.Time  `json:"createdAt"`
}

type Tenant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}
