package telegramnotify

import (
	"crypto/rand"
	"math/big"
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type TelegramNotificationSettings struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	BotToken  string    `json:"botToken"`
	ChatID    string    `json:"chatId"`
	IsEnabled bool      `json:"isEnabled"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type AdminOTP struct {
	ID        string    `json:"id"`
	AdminID   string    `json:"adminId"`
	OTPCode   string    `json:"otpCode"`
	ExpiresAt time.Time `json:"expiresAt"`
	IsUsed    bool      `json:"isUsed"`
	CreatedAt time.Time `json:"createdAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	// Auto-migrate: create tables if they don't exist
	db.DB.Exec(`CREATE TABLE IF NOT EXISTS telegram_notification_settings (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		tenant_id UUID NOT NULL UNIQUE,
		bot_token TEXT NOT NULL DEFAULT '',
		chat_id TEXT NOT NULL DEFAULT '',
		is_enabled BOOLEAN DEFAULT false,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	)`)
	db.DB.Exec(`CREATE TABLE IF NOT EXISTS admin_otp (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		admin_id UUID NOT NULL,
		otp_code VARCHAR(10) NOT NULL,
		expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
		is_used BOOLEAN DEFAULT false,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	)`)
	return &Repository{db: db}
}

// GetByTenantID returns telegram notification settings for a tenant
func (r *Repository) GetByTenantID(tenantID string) (*TelegramNotificationSettings, error) {
	query := `
		SELECT id, tenant_id, bot_token, chat_id, is_enabled, created_at, updated_at
		FROM telegram_notification_settings
		WHERE tenant_id = $1
	`

	settings := &TelegramNotificationSettings{}
	err := r.db.DB.QueryRow(query, tenantID).Scan(
		&settings.ID,
		&settings.TenantID,
		&settings.BotToken,
		&settings.ChatID,
		&settings.IsEnabled,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

// Create creates new telegram notification settings
func (r *Repository) Create(settings *TelegramNotificationSettings) error {
	query := `
		INSERT INTO telegram_notification_settings (tenant_id, bot_token, chat_id, is_enabled)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	return r.db.DB.QueryRow(
		query,
		settings.TenantID,
		settings.BotToken,
		settings.ChatID,
		settings.IsEnabled,
	).Scan(&settings.ID, &settings.CreatedAt, &settings.UpdatedAt)
}

// Update updates telegram notification settings
func (r *Repository) Update(settings *TelegramNotificationSettings) error {
	query := `
		UPDATE telegram_notification_settings
		SET bot_token = $1, chat_id = $2, is_enabled = $3, updated_at = NOW()
		WHERE tenant_id = $4
		RETURNING updated_at
	`

	return r.db.DB.QueryRow(
		query,
		settings.BotToken,
		settings.ChatID,
		settings.IsEnabled,
		settings.TenantID,
	).Scan(&settings.UpdatedAt)
}

// Upsert creates or updates telegram notification settings
func (r *Repository) Upsert(settings *TelegramNotificationSettings) error {
	query := `
		INSERT INTO telegram_notification_settings (tenant_id, bot_token, chat_id, is_enabled)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id) DO UPDATE SET
			bot_token = EXCLUDED.bot_token,
			chat_id = EXCLUDED.chat_id,
			is_enabled = EXCLUDED.is_enabled,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`

	return r.db.DB.QueryRow(
		query,
		settings.TenantID,
		settings.BotToken,
		settings.ChatID,
		settings.IsEnabled,
	).Scan(&settings.ID, &settings.CreatedAt, &settings.UpdatedAt)
}

// Delete deletes telegram notification settings
func (r *Repository) Delete(tenantID string) error {
	query := `DELETE FROM telegram_notification_settings WHERE tenant_id = $1`
	_, err := r.db.DB.Exec(query, tenantID)
	return err
}

// CreateOTP creates a new OTP for an admin
func (r *Repository) CreateOTP(adminID string) (*AdminOTP, error) {
	// Generate 6-digit OTP
	otpCode, err := generateOTP(6)
	if err != nil {
		return nil, err
	}

	// OTP expires in 5 minutes
	expiresAt := time.Now().Add(5 * time.Minute)

	query := `
		INSERT INTO admin_otp (admin_id, otp_code, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	otp := &AdminOTP{
		AdminID:   adminID,
		OTPCode:   otpCode,
		ExpiresAt: expiresAt,
		IsUsed:    false,
	}

	err = r.db.DB.QueryRow(query, adminID, otpCode, expiresAt).Scan(&otp.ID, &otp.CreatedAt)
	if err != nil {
		return nil, err
	}

	return otp, nil
}

// VerifyOTP verifies an OTP code for an admin
func (r *Repository) VerifyOTP(adminID, otpCode string) (bool, error) {
	query := `
		UPDATE admin_otp
		SET is_used = true
		WHERE admin_id = $1 AND otp_code = $2 AND expires_at > NOW() AND is_used = false
		RETURNING id
	`

	var id string
	err := r.db.DB.QueryRow(query, adminID, otpCode).Scan(&id)
	if err != nil {
		return false, nil // OTP not found or expired
	}

	return true, nil
}

// CleanupExpiredOTPs removes expired OTPs
func (r *Repository) CleanupExpiredOTPs() error {
	query := `DELETE FROM admin_otp WHERE expires_at < NOW() OR is_used = true`
	_, err := r.db.DB.Exec(query)
	return err
}

// GetTenantIDByAdminID returns the tenant ID for an admin
func (r *Repository) GetTenantIDByAdminID(adminID string) (string, error) {
	query := `SELECT tenant_id FROM admins WHERE id = $1`
	var tenantID string
	err := r.db.DB.QueryRow(query, adminID).Scan(&tenantID)
	return tenantID, err
}

// generateOTP generates a random numeric OTP of specified length
func generateOTP(length int) (string, error) {
	const digits = "0123456789"
	otp := make([]byte, length)
	for i := range otp {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		otp[i] = digits[num.Int64()]
	}
	return string(otp), nil
}
