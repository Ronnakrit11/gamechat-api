package auth

import (
	"errors"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo      *Repository
	jwtSecret string
}

func NewService(repo *Repository, jwtSecret string) *Service {
	return &Service{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *Service) Register(email, password, name string) (*User, string, error) {
	// Check if user exists
	existing, _ := s.repo.GetByEmail(email)
	if existing != nil {
		return nil, "", errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", errors.New("failed to hash password")
	}

	// Create user (registered = primary owner)
	user := &User{
		Email:          email,
		Password:       string(hashedPassword),
		Name:           name,
		IsPrimaryOwner: true,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, "", errors.New("failed to create user")
	}

	// Generate token
	token, err := s.generateToken(user)
	if err != nil {
		return nil, "", errors.New("failed to generate token")
	}

	return user, token, nil
}

func (s *Service) Login(email, password string) (*User, string, error) {
	log.Printf("Login attempt for email: %s", email)
	user, err := s.repo.GetByEmail(email)
	if err != nil {
		log.Printf("GetByEmail error: %v", err)
		return nil, "", errors.New("invalid credentials")
	}
	log.Printf("Found user: %s, password hash length: %d", user.Email, len(user.Password))

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		log.Printf("Password compare error: %v", err)
		return nil, "", errors.New("invalid credentials")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, "", errors.New("failed to generate token")
	}

	return user, token, nil
}

func (s *Service) GetByID(id string) (*User, error) {
	return s.repo.GetByID(id)
}

// LoginOrRegisterGoogle finds a user by email, or creates one if none exists
// yet. The caller (platform.Service) has already verified the email via
// Google's ID token, so no password check happens here — a random,
// never-shown password is set for newly created accounts, since the users
// table requires one but this account will only ever be accessed via Google.
// Returns (user, token, isNewUser, error).
func (s *Service) LoginOrRegisterGoogle(email, name string) (*User, string, bool, error) {
	existing, _ := s.repo.GetByEmail(email)
	if existing != nil {
		token, err := s.generateToken(existing)
		if err != nil {
			return nil, "", false, errors.New("failed to generate token")
		}
		return existing, token, false, nil
	}

	randomPassword := uuid.New().String()
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", false, errors.New("failed to hash password")
	}

	if name == "" {
		name = email
	}

	user := &User{
		Email:          email,
		Password:       string(hashedPassword),
		Name:           name,
		IsPrimaryOwner: true,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, "", false, errors.New("failed to create user")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, "", false, errors.New("failed to generate token")
	}

	return user, token, true, nil
}

// GenerateTokenForUser re-fetches a user and issues a fresh JWT. Used after a
// side effect (like assigning a platform package) changes claims that were
// already baked into a token issued earlier in the same request.
func (s *Service) GenerateTokenForUser(id string) (string, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return "", err
	}
	return s.generateToken(user)
}

func (s *Service) generateToken(user *User) (string, error) {
	claims := jwt.MapClaims{
		"sub":              user.ID,
		"email":            user.Email,
		"tenant_id":        user.TenantID,
		"role":             user.Role,
		"is_primary_owner": user.IsPrimaryOwner,
		"allowed_channels": user.AllowedChannels,
		"package_id":       user.PackageID,
		"exp":              time.Now().Add(time.Hour * 24 * 7).Unix(),
		"iat":              time.Now().Unix(),
	}
	if user.PackageExpiresAt != nil {
		claims["package_expires_at"] = user.PackageExpiresAt.Unix()
	}

	// Add package limits to token if user has a package
	if user.PackageID != "" {
		var maxLine, maxWhatsapp, maxFacebook, maxTelegram, maxInstagram int
		err := s.repo.db.DB.QueryRow(`
			SELECT max_line_accounts, max_whatsapp_accounts, max_facebook_pages, max_telegram_accounts, max_instagram_accounts
			FROM packages WHERE id = $1
		`, user.PackageID).Scan(&maxLine, &maxWhatsapp, &maxFacebook, &maxTelegram, &maxInstagram)
		if err == nil {
			claims["max_line_accounts"] = maxLine
			claims["max_whatsapp_accounts"] = maxWhatsapp
			claims["max_facebook_pages"] = maxFacebook
			claims["max_telegram_accounts"] = maxTelegram
			claims["max_instagram_accounts"] = maxInstagram
		}
	}

	// Add allowed modules to token if a platform owner assigned a package.
	// Used by the frontend sidebar to filter menu items; existing accounts
	// without a platform package are unaffected (full menu, as before).
	if user.PlatformPackageID != "" {
		var modules []string
		err := s.repo.db.DB.QueryRow(`
			SELECT COALESCE(modules, '{}') FROM platform_packages WHERE id = $1
		`, user.PlatformPackageID).Scan(pq.Array(&modules))
		if err == nil {
			claims["platform_modules"] = modules
		}
		if user.PlatformPackageExpiresAt != nil {
			claims["platform_package_expires_at"] = user.PlatformPackageExpiresAt.Unix()
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *Service) ListByTenantID(tenantID string) ([]*User, error) {
	return s.repo.GetByTenantID(tenantID)
}

func (s *Service) CreateUserInTenant(email, password, name, tenantID, role string, allowedChannels []string, packageID string) (*User, error) {
	existing, _ := s.repo.GetByEmail(email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	if allowedChannels == nil {
		allowedChannels = []string{}
	}

	// If role is owner, create a new tenant so they have isolated data
	// NOT primary owner — created from /owner dashboard
	if role == "owner" {
		user := &User{
			Email:          email,
			Password:       string(hashedPassword),
			Name:           name,
			Role:           "owner",
			IsPrimaryOwner: false,
		}
		if err := s.repo.Create(user); err != nil {
			return nil, errors.New("failed to create owner with new tenant")
		}
		return user, nil
	}

	user := &User{
		Email:           email,
		Password:        string(hashedPassword),
		Name:            name,
		TenantID:        tenantID,
		Role:            role,
		AllowedChannels: allowedChannels,
		PackageID:       packageID,
	}

	// Calculate package expiry if package is set
	if packageID != "" {
		// Get package duration from database
		var durationDays int
		err := s.repo.db.DB.QueryRow("SELECT duration_days FROM packages WHERE id = $1", packageID).Scan(&durationDays)
		if err == nil && durationDays > 0 {
			expiresAt := time.Now().AddDate(0, 0, durationDays)
			user.PackageExpiresAt = &expiresAt
		}
	}

	if err := s.repo.CreateUserInTenant(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

func (s *Service) Update(user *User) error {
	return s.repo.Update(user)
}

func (s *Service) UpdateWithPackage(user *User, packageID string) error {
	// If package changed, recalculate expiry
	if packageID != "" && packageID != user.PackageID {
		user.PackageID = packageID
		var durationDays int
		err := s.repo.db.DB.QueryRow("SELECT duration_days FROM packages WHERE id = $1", packageID).Scan(&durationDays)
		if err == nil && durationDays > 0 {
			expiresAt := time.Now().AddDate(0, 0, durationDays)
			user.PackageExpiresAt = &expiresAt
		}
	}
	return s.repo.Update(user)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
