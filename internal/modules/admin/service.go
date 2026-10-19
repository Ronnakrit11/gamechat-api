package admin

import (
	"errors"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ronnakrit/chat-api/internal/modules/telegramnotify"
	"golang.org/x/crypto/bcrypt"
)

var validRoles = map[string]bool{"admin": true, "super_admin": true, "manager": true, "doctor": true}

type Service struct {
	repo           *Repository
	jwtSecret      string
	telegramNotify *telegramnotify.Service
}

func NewService(repo *Repository, jwtSecret string) *Service {
	return &Service{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *Service) SetTelegramNotifyService(telegramNotify *telegramnotify.Service) {
	s.telegramNotify = telegramNotify
}

func (s *Service) Create(tenantID, email, password, name, role string, workShiftID *string, allowedMenus []string, doctorID *string) (*Admin, error) {
	// Validate role
	if role != "" && !validRoles[role] {
		return nil, errors.New("invalid role, must be 'admin', 'super_admin', 'manager' or 'doctor'")
	}

	doctorID, err := s.resolveDoctor(tenantID, "", role, doctorID)
	if err != nil {
		return nil, err
	}

	// Check if admin with same email exists in tenant
	existing, _ := s.repo.GetByTenantAndEmail(tenantID, email)
	if existing != nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	admin := &Admin{
		TenantID:     tenantID,
		Email:        email,
		Password:     string(hashedPassword),
		Name:         name,
		Role:         role,
		Status:       "active",
		WorkShiftID:  workShiftID,
		AllowedMenus: allowedMenus,
		DoctorID:     doctorID,
	}

	if err := s.repo.Create(admin); err != nil {
		log.Printf("[Admin] Failed to create admin (tenant=%s, email=%s): %v", tenantID, email, err)
		return nil, errors.New("failed to create admin")
	}

	return admin, nil
}

func (s *Service) List(tenantID string) ([]*Admin, error) {
	return s.repo.List(tenantID)
}

func (s *Service) GetByID(id string) (*Admin, error) {
	return s.repo.GetByID(id)
}

func (s *Service) Update(id, email, name, role, status string, workShiftID *string, allowedMenus []string, doctorID *string) (*Admin, error) {
	admin, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("admin not found")
	}

	// Check if email is taken by another admin
	if email != admin.Email {
		exists, _ := s.repo.ExistsByEmail(admin.TenantID, email, id)
		if exists {
			return nil, errors.New("email already exists")
		}
	}

	doctorID, err = s.resolveDoctor(admin.TenantID, id, role, doctorID)
	if err != nil {
		return nil, err
	}

	admin.Email = email
	admin.Name = name
	admin.Role = role
	admin.Status = status
	admin.WorkShiftID = workShiftID
	admin.AllowedMenus = allowedMenus
	admin.DoctorID = doctorID

	if err := s.repo.Update(admin); err != nil {
		return nil, errors.New("failed to update admin")
	}

	return admin, nil
}

// resolveDoctor validates the doctor link: required (and unique) for role
// "doctor", dropped for every other role.
func (s *Service) resolveDoctor(tenantID, selfID, role string, doctorID *string) (*string, error) {
	if role != "doctor" {
		return nil, nil
	}
	if doctorID == nil || *doctorID == "" {
		return nil, errors.New("doctor role must be linked to a doctor")
	}
	ok, taken, err := s.repo.DoctorLinkState(tenantID, *doctorID, selfID)
	if err != nil || !ok {
		return nil, errors.New("doctor not found")
	}
	if taken {
		return nil, errors.New("this doctor is already linked to another account")
	}
	return doctorID, nil
}

func (s *Service) UpdatePassword(id, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}
	return s.repo.UpdatePassword(id, string(hashedPassword))
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *Service) GetChannelAssignments(adminID string) ([]ChannelAssignment, error) {
	return s.repo.GetChannelAssignments(adminID)
}

func (s *Service) SetChannelAssignments(adminID string, assignments []ChannelAssignment) error {
	return s.repo.SetChannelAssignments(adminID, assignments)
}

func (s *Service) GetAssignedChannelIDs(adminID, channelType string) ([]string, error) {
	return s.repo.GetAssignedChannelIDs(adminID, channelType)
}

func (s *Service) Login(email, password string) (*Admin, string, bool, error) {
	admin, err := s.repo.GetByEmail(email)
	if err != nil {
		return nil, "", false, errors.New("invalid credentials")
	}

	if admin.Status != "active" {
		return nil, "", false, errors.New("account is inactive")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password)); err != nil {
		return nil, "", false, errors.New("invalid credentials")
	}

	// Check if OTP is required (telegram notification is configured and enabled)
	if s.telegramNotify != nil {
		settings, err := s.telegramNotify.GetSettings(admin.TenantID)
		if err == nil && settings != nil && settings.IsEnabled {
			// Send OTP via Telegram
			err = s.telegramNotify.SendOTP(admin.ID, admin.Name, admin.Email)
			if err != nil {
				return nil, "", false, errors.New("failed to send OTP: " + err.Error())
			}
			return admin, "", true, nil // requireOTP = true
		}
	}

	// No OTP required, generate token directly
	token, err := s.generateToken(admin)
	if err != nil {
		return nil, "", false, errors.New("failed to generate token")
	}

	return admin, token, false, nil
}

func (s *Service) VerifyOTP(adminID, otpCode string) (*Admin, string, error) {
	admin, err := s.repo.GetByID(adminID)
	if err != nil {
		return nil, "", errors.New("admin not found")
	}

	if s.telegramNotify == nil {
		return nil, "", errors.New("OTP service not configured")
	}

	valid, err := s.telegramNotify.VerifyOTP(adminID, otpCode)
	if err != nil || !valid {
		return nil, "", errors.New("invalid or expired OTP")
	}

	token, err := s.generateToken(admin)
	if err != nil {
		return nil, "", errors.New("failed to generate token")
	}

	return admin, token, nil
}

func (s *Service) generateToken(admin *Admin) (string, error) {
	claims := jwt.MapClaims{
		"sub":           admin.ID,
		"email":         admin.Email,
		"name":          admin.Name,
		"tenant_id":     admin.TenantID,
		"role":          admin.Role,
		"type":          "admin",
		"allowed_menus": admin.AllowedMenus,
		"doctor_id":     admin.DoctorID,
		"exp":           time.Now().Add(time.Hour * 24 * 7).Unix(),
		"iat":           time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
