package pkg

import (
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"

	"github.com/google/uuid"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(pkg *Package) error {
	pkg.ID = uuid.New().String()
	pkg.CreatedAt = time.Now()
	pkg.UpdatedAt = time.Now()

	query := `
		INSERT INTO packages (id, tenant_id, name, description, duration_days, 
			max_line_accounts, max_whatsapp_accounts, max_facebook_pages, 
			max_telegram_accounts, max_instagram_accounts, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	_, err := r.db.DB.Exec(query,
		pkg.ID, pkg.TenantID, pkg.Name, pkg.Description, pkg.DurationDays,
		pkg.MaxLineAccounts, pkg.MaxWhatsAppAccounts, pkg.MaxFacebookPages,
		pkg.MaxTelegramAccounts, pkg.MaxInstagramAccounts, pkg.IsActive,
		pkg.CreatedAt, pkg.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*Package, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(description, ''), duration_days,
			max_line_accounts, max_whatsapp_accounts, max_facebook_pages,
			max_telegram_accounts, max_instagram_accounts, is_active, created_at, updated_at
		FROM packages
		WHERE id = $1
	`

	pkg := &Package{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&pkg.ID, &pkg.TenantID, &pkg.Name, &pkg.Description, &pkg.DurationDays,
		&pkg.MaxLineAccounts, &pkg.MaxWhatsAppAccounts, &pkg.MaxFacebookPages,
		&pkg.MaxTelegramAccounts, &pkg.MaxInstagramAccounts, &pkg.IsActive,
		&pkg.CreatedAt, &pkg.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return pkg, nil
}

func (r *Repository) List(tenantID string) ([]*Package, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(description, ''), duration_days,
			max_line_accounts, max_whatsapp_accounts, max_facebook_pages,
			max_telegram_accounts, max_instagram_accounts, is_active, created_at, updated_at
		FROM packages
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var packages []*Package
	for rows.Next() {
		pkg := &Package{}
		if err := rows.Scan(
			&pkg.ID, &pkg.TenantID, &pkg.Name, &pkg.Description, &pkg.DurationDays,
			&pkg.MaxLineAccounts, &pkg.MaxWhatsAppAccounts, &pkg.MaxFacebookPages,
			&pkg.MaxTelegramAccounts, &pkg.MaxInstagramAccounts, &pkg.IsActive,
			&pkg.CreatedAt, &pkg.UpdatedAt,
		); err != nil {
			return nil, err
		}
		packages = append(packages, pkg)
	}
	return packages, nil
}

func (r *Repository) Update(pkg *Package) error {
	pkg.UpdatedAt = time.Now()

	query := `
		UPDATE packages
		SET name = $1, description = $2, duration_days = $3,
			max_line_accounts = $4, max_whatsapp_accounts = $5, max_facebook_pages = $6,
			max_telegram_accounts = $7, max_instagram_accounts = $8, is_active = $9, updated_at = $10
		WHERE id = $11
	`

	_, err := r.db.DB.Exec(query,
		pkg.Name, pkg.Description, pkg.DurationDays,
		pkg.MaxLineAccounts, pkg.MaxWhatsAppAccounts, pkg.MaxFacebookPages,
		pkg.MaxTelegramAccounts, pkg.MaxInstagramAccounts, pkg.IsActive,
		pkg.UpdatedAt, pkg.ID,
	)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM packages WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}
