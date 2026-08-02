package platform

import (
	"errors"
	"time"

	"github.com/ronnakrit/chat-api/internal/modules/auth"
)

type Service struct {
	repo        *Repository
	authService *auth.Service
}

func NewService(repo *Repository, authService *auth.Service) *Service {
	return &Service{repo: repo, authService: authService}
}

// ---- Packages ----

func (s *Service) ListPackages() ([]*Package, error) {
	return s.repo.ListPackages()
}

func (s *Service) GetPackage(id string) (*Package, error) {
	return s.repo.GetPackage(id)
}

func (s *Service) CreatePackage(p *Package) error {
	if p.Name == "" {
		return errors.New("package name is required")
	}
	if p.DurationDays <= 0 {
		p.DurationDays = 30
	}
	p.Modules = sanitizeModules(p.Modules)
	return s.repo.CreatePackage(p)
}

func (s *Service) UpdatePackage(p *Package) error {
	if p.Name == "" {
		return errors.New("package name is required")
	}
	if p.DurationDays <= 0 {
		p.DurationDays = 30
	}
	p.Modules = sanitizeModules(p.Modules)
	return s.repo.UpdatePackage(p)
}

func (s *Service) DeletePackage(id string) error {
	return s.repo.DeletePackage(id)
}

func sanitizeModules(modules []string) []string {
	valid := ValidModuleKeys()
	out := make([]string, 0, len(modules))
	for _, m := range modules {
		if valid[m] {
			out = append(out, m)
		}
	}
	return out
}

// ---- Tenants ----

func (s *Service) ListTenants() ([]*Tenant, error) {
	return s.repo.ListTenants()
}

// ---- Accounts ----

func (s *Service) ListAccounts() ([]*Account, error) {
	return s.repo.ListAccounts()
}

func (s *Service) GetAccount(id string) (*Account, error) {
	return s.repo.GetAccount(id)
}

// CreateAccount creates an "owner" (new tenant) or "user" (existing tenant)
// account by delegating to auth.Service, then optionally assigns a platform
// package with a freshly computed expiry.
func (s *Service) CreateAccount(email, password, name, role, tenantID, packageID string) (*Account, error) {
	if role != "owner" && role != "user" {
		return nil, errors.New("role must be 'owner' or 'user'")
	}
	if role == "user" && tenantID == "" {
		return nil, errors.New("tenant is required for role 'user'")
	}

	user, err := s.authService.CreateUserInTenant(email, password, name, tenantID, role, nil, "")
	if err != nil {
		return nil, err
	}

	if packageID != "" {
		if err := s.assignPackage(user.ID, packageID); err != nil {
			return nil, err
		}
	}

	return s.repo.GetAccount(user.ID)
}

func (s *Service) UpdateAccount(id, name, packageID string) (*Account, error) {
	existing, err := s.repo.GetAccount(id)
	if err != nil {
		return nil, errors.New("account not found")
	}

	if name != "" && name != existing.Name {
		if err := s.repo.UpdateAccountName(id, name); err != nil {
			return nil, err
		}
	}

	if packageID != "" && packageID != existing.PlatformPackageID {
		if err := s.assignPackage(id, packageID); err != nil {
			return nil, err
		}
	}

	return s.repo.GetAccount(id)
}

func (s *Service) assignPackage(userID, packageID string) error {
	days, err := s.repo.GetPackageDuration(packageID)
	if err != nil {
		return errors.New("package not found")
	}
	expiresAt := time.Now().AddDate(0, 0, days)
	return s.repo.AssignPackage(userID, packageID, expiresAt)
}

// Renew extends the account's platform package expiry by the package's
// duration_days, counted from whichever is later: now, or the current
// expiry (so renewing early doesn't waste remaining days).
func (s *Service) Renew(userID string) (*Account, error) {
	packageID, expiresAt, err := s.repo.GetAccountPackageState(userID)
	if err != nil {
		return nil, errors.New("account not found")
	}
	if packageID == "" {
		return nil, errors.New("account has no package assigned")
	}

	days, err := s.repo.GetPackageDuration(packageID)
	if err != nil {
		return nil, errors.New("package not found")
	}

	base := time.Now()
	if expiresAt != nil && expiresAt.After(base) {
		base = *expiresAt
	}
	newExpiry := base.AddDate(0, 0, days)

	if err := s.repo.AssignPackage(userID, packageID, newExpiry); err != nil {
		return nil, err
	}

	return s.repo.GetAccount(userID)
}

func (s *Service) DeleteAccount(id string) error {
	return s.repo.DeleteAccount(id)
}
