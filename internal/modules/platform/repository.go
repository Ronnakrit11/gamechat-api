package platform

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// PlatformTenantID is the sentinel tenant housing platform_owner accounts.
// Kept in sync with cmd/migrate/main.go's PlatformTenantID.
const PlatformTenantID = "00000000-0000-0000-0000-000000000001"

// ---- Packages ----

func (r *Repository) ListPackages() ([]*Package, error) {
	rows, err := r.db.DB.Query(`
		SELECT id, name, COALESCE(description, ''), duration_days, COALESCE(modules, '{}'), is_active, COALESCE(is_default_trial, false), created_at, updated_at
		FROM platform_packages
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var packages []*Package
	for rows.Next() {
		p := &Package{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.DurationDays, pq.Array(&p.Modules), &p.IsActive, &p.IsDefaultTrial, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		packages = append(packages, p)
	}
	return packages, nil
}

func (r *Repository) GetPackage(id string) (*Package, error) {
	p := &Package{}
	err := r.db.DB.QueryRow(`
		SELECT id, name, COALESCE(description, ''), duration_days, COALESCE(modules, '{}'), is_active, COALESCE(is_default_trial, false), created_at, updated_at
		FROM platform_packages WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.Description, &p.DurationDays, pq.Array(&p.Modules), &p.IsActive, &p.IsDefaultTrial, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// GetDefaultTrialPackage returns the package an owner has designated (via the
// "is_default_trial" toggle in Platform Packages) as the one to auto-assign
// to new Google sign-ups.
func (r *Repository) GetDefaultTrialPackage() (*Package, error) {
	p := &Package{}
	err := r.db.DB.QueryRow(`
		SELECT id, name, COALESCE(description, ''), duration_days, COALESCE(modules, '{}'), is_active, COALESCE(is_default_trial, false), created_at, updated_at
		FROM platform_packages WHERE is_default_trial = true LIMIT 1
	`).Scan(&p.ID, &p.Name, &p.Description, &p.DurationDays, pq.Array(&p.Modules), &p.IsActive, &p.IsDefaultTrial, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// clearDefaultTrial unsets the is_default_trial flag on every package so at
// most one package can carry it at a time.
func (r *Repository) clearDefaultTrial() error {
	_, err := r.db.DB.Exec(`UPDATE platform_packages SET is_default_trial = false WHERE is_default_trial = true`)
	return err
}

func (r *Repository) CreatePackage(p *Package) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	if p.Modules == nil {
		p.Modules = []string{}
	}
	if p.IsDefaultTrial {
		if err := r.clearDefaultTrial(); err != nil {
			return err
		}
	}
	_, err := r.db.DB.Exec(`
		INSERT INTO platform_packages (id, name, description, duration_days, modules, is_active, is_default_trial, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, p.ID, p.Name, p.Description, p.DurationDays, pq.Array(p.Modules), p.IsActive, p.IsDefaultTrial, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *Repository) UpdatePackage(p *Package) error {
	p.UpdatedAt = time.Now()
	if p.Modules == nil {
		p.Modules = []string{}
	}
	if p.IsDefaultTrial {
		if err := r.clearDefaultTrial(); err != nil {
			return err
		}
	}
	_, err := r.db.DB.Exec(`
		UPDATE platform_packages
		SET name = $1, description = $2, duration_days = $3, modules = $4, is_active = $5, is_default_trial = $6, updated_at = $7
		WHERE id = $8
	`, p.Name, p.Description, p.DurationDays, pq.Array(p.Modules), p.IsActive, p.IsDefaultTrial, p.UpdatedAt, p.ID)
	return err
}

// GetPackageByName looks up an active package by exact name (used to find/seed
// the auto-assigned trial package for Google sign-ups).
func (r *Repository) GetPackageByName(name string) (*Package, error) {
	p := &Package{}
	err := r.db.DB.QueryRow(`
		SELECT id, name, COALESCE(description, ''), duration_days, COALESCE(modules, '{}'), is_active, COALESCE(is_default_trial, false), created_at, updated_at
		FROM platform_packages WHERE name = $1
	`, name).Scan(&p.ID, &p.Name, &p.Description, &p.DurationDays, pq.Array(&p.Modules), &p.IsActive, &p.IsDefaultTrial, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) DeletePackage(id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM platform_packages WHERE id = $1`, id)
	return err
}

// ---- Tenants ----

func (r *Repository) ListTenants() ([]*Tenant, error) {
	rows, err := r.db.DB.Query(`
		SELECT id, name FROM tenants WHERE id != $1 ORDER BY name
	`, PlatformTenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []*Tenant
	for rows.Next() {
		t := &Tenant{}
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, nil
}

// ---- Accounts (cross-tenant users) ----

func (r *Repository) ListAccounts() ([]*Account, error) {
	rows, err := r.db.DB.Query(`
		SELECT u.id, u.email, u.name, COALESCE(u.role, 'owner'), u.tenant_id, COALESCE(t.name, ''),
		       COALESCE(u.is_primary_owner, false),
		       COALESCE(u.platform_package_id::text, ''), COALESCE(pp.name, ''), u.platform_package_expires_at,
		       u.created_at
		FROM users u
		LEFT JOIN tenants t ON t.id = u.tenant_id
		LEFT JOIN platform_packages pp ON pp.id = u.platform_package_id
		WHERE u.role != 'platform_owner'
		ORDER BY u.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*Account
	for rows.Next() {
		a := &Account{}
		if err := rows.Scan(&a.ID, &a.Email, &a.Name, &a.Role, &a.TenantID, &a.TenantName,
			&a.IsPrimaryOwner, &a.PlatformPackageID, &a.PlatformPackageName, &a.PlatformPackageExpiresAt,
			&a.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, nil
}

func (r *Repository) GetAccount(id string) (*Account, error) {
	a := &Account{}
	err := r.db.DB.QueryRow(`
		SELECT u.id, u.email, u.name, COALESCE(u.role, 'owner'), u.tenant_id, COALESCE(t.name, ''),
		       COALESCE(u.is_primary_owner, false),
		       COALESCE(u.platform_package_id::text, ''), COALESCE(pp.name, ''), u.platform_package_expires_at,
		       u.created_at
		FROM users u
		LEFT JOIN tenants t ON t.id = u.tenant_id
		LEFT JOIN platform_packages pp ON pp.id = u.platform_package_id
		WHERE u.id = $1 AND u.role != 'platform_owner'
	`, id).Scan(&a.ID, &a.Email, &a.Name, &a.Role, &a.TenantID, &a.TenantName,
		&a.IsPrimaryOwner, &a.PlatformPackageID, &a.PlatformPackageName, &a.PlatformPackageExpiresAt,
		&a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *Repository) UpdateAccountName(id, name string) error {
	_, err := r.db.DB.Exec(`UPDATE users SET name = $1, updated_at = NOW() WHERE id = $2`, name, id)
	return err
}

func (r *Repository) AssignPackage(userID, packageID string, expiresAt time.Time) error {
	var pkgID interface{}
	if packageID != "" {
		pkgID = packageID
	}
	_, err := r.db.DB.Exec(`
		UPDATE users SET platform_package_id = $1, platform_package_expires_at = $2, updated_at = NOW()
		WHERE id = $3
	`, pkgID, expiresAt, userID)
	return err
}

func (r *Repository) ClearPackage(userID string) error {
	_, err := r.db.DB.Exec(`
		UPDATE users SET platform_package_id = NULL, platform_package_expires_at = NULL, updated_at = NOW()
		WHERE id = $1
	`, userID)
	return err
}

// GetPackageDuration returns the duration_days for a package, used to compute renewal.
func (r *Repository) GetPackageDuration(packageID string) (int, error) {
	var days int
	err := r.db.DB.QueryRow(`SELECT duration_days FROM platform_packages WHERE id = $1`, packageID).Scan(&days)
	return days, err
}

// GetAccountPackageState returns the account's current platform_package_id and expiry, used for renewal math.
func (r *Repository) GetAccountPackageState(userID string) (packageID string, expiresAt *time.Time, err error) {
	var pkgID sql.NullString
	err = r.db.DB.QueryRow(`SELECT COALESCE(platform_package_id::text, ''), platform_package_expires_at FROM users WHERE id = $1`, userID).Scan(&pkgID, &expiresAt)
	return pkgID.String, expiresAt, err
}

func (r *Repository) DeleteAccount(id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM users WHERE id = $1 AND role != 'platform_owner'`, id)
	return err
}
