package companyinfo

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Get(tenantID string) (*CompanyInfo, error) {
	query := `
		SELECT id, tenant_id, COALESCE(company_name, ''), COALESCE(address, ''), COALESCE(tax_id, ''),
			COALESCE(phone, ''), COALESCE(email, ''), COALESCE(logo_url, ''), created_at, updated_at
		FROM company_info
		WHERE tenant_id = $1
	`

	info := &CompanyInfo{}
	err := r.db.DB.QueryRow(query, tenantID).Scan(
		&info.ID, &info.TenantID, &info.CompanyName, &info.Address, &info.TaxID,
		&info.Phone, &info.Email, &info.LogoURL, &info.CreatedAt, &info.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return info, nil
}

func (r *Repository) Upsert(info *CompanyInfo) error {
	info.UpdatedAt = time.Now()

	query := `
		INSERT INTO company_info (id, tenant_id, company_name, address, tax_id, phone, email, logo_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (tenant_id) DO UPDATE SET
			company_name = EXCLUDED.company_name,
			address = EXCLUDED.address,
			tax_id = EXCLUDED.tax_id,
			phone = EXCLUDED.phone,
			email = EXCLUDED.email,
			logo_url = EXCLUDED.logo_url,
			updated_at = EXCLUDED.updated_at
	`

	if info.ID == "" {
		info.ID = uuid.New().String()
		info.CreatedAt = time.Now()
	}

	_, err := r.db.DB.Exec(query,
		info.ID, info.TenantID, info.CompanyName, info.Address, info.TaxID,
		info.Phone, info.Email, info.LogoURL, info.CreatedAt, info.UpdatedAt,
	)
	return err
}
