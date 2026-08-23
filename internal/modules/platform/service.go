package platform

import (
	"errors"
	"time"

	"github.com/ronnakrit/chat-api/internal/modules/auth"
)

type Service struct {
	repo           *Repository
	authService    *auth.Service
	googleClientID string
}

func NewService(repo *Repository, authService *auth.Service, googleClientID string) *Service {
	return &Service{repo: repo, authService: authService, googleClientID: googleClientID}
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

// ---- Google Sign-In ----

// trialPackageName is the platform package auto-assigned to new Google
// sign-ups. Kept as one well-known name so repeated sign-ups reuse the same
// package row instead of creating duplicates.
const trialPackageName = "Trial 7 วัน"

// getOrCreateTrialPackage returns the package to grant new Google sign-ups:
// whichever package an owner has marked as the default trial in Platform
// Packages, if any. Only when none has been designated does it fall back to
// auto-creating a catch-all "Trial 7 วัน" package with every module enabled,
// so Google Sign-In still works out of the box before an owner configures one.
func (s *Service) getOrCreateTrialPackage() (*Package, error) {
	if pkg, err := s.repo.GetDefaultTrialPackage(); err == nil {
		return pkg, nil
	}

	if pkg, err := s.repo.GetPackageByName(trialPackageName); err == nil {
		return pkg, nil
	}

	allModules := make([]string, 0, len(ModuleRegistry))
	for _, m := range ModuleRegistry {
		allModules = append(allModules, m.Key)
	}

	pkg := &Package{
		Name:           trialPackageName,
		Description:    "แพ็กเกจทดลองใช้งานฟรี 7 วัน สำหรับผู้สมัครใหม่ผ่าน Google",
		DurationDays:   7,
		Modules:        allModules,
		IsActive:       true,
		IsDefaultTrial: true,
	}
	if err := s.repo.CreatePackage(pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

// SignInWithGoogle verifies a Google Sign-In ID token, then logs the user in
// (or registers them, if this is their first time). New accounts are
// automatically granted the 7-day trial platform package.
// Returns (user, jwt, isNewUser, error).
func (s *Service) SignInWithGoogle(credential string) (*auth.User, string, bool, error) {
	info, err := verifyGoogleIDToken(credential, s.googleClientID)
	if err != nil {
		return nil, "", false, err
	}

	user, token, isNew, err := s.authService.LoginOrRegisterGoogle(info.Email, info.Name)
	if err != nil {
		return nil, "", false, err
	}

	if isNew {
		trialPkg, pkgErr := s.getOrCreateTrialPackage()
		if pkgErr == nil {
			if assignErr := s.assignPackage(user.ID, trialPkg.ID); assignErr == nil {
				// The token above was generated before the trial package was
				// assigned, so its claims don't carry the trial's module
				// access yet — reissue it now that the assignment landed.
				if freshToken, tokErr := s.authService.GenerateTokenForUser(user.ID); tokErr == nil {
					token = freshToken
				}
			}
		}
	}

	return user, token, isNew, nil
}
