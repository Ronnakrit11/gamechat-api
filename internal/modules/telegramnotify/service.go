package telegramnotify

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetSettings(tenantID string) (*TelegramNotificationSettings, error) {
	return s.repo.GetByTenantID(tenantID)
}

func (s *Service) SaveSettings(tenantID, botToken, chatID string, isEnabled bool) (*TelegramNotificationSettings, error) {
	if botToken == "" || chatID == "" {
		return nil, errors.New("bot token and chat ID are required")
	}

	settings := &TelegramNotificationSettings{
		TenantID:  tenantID,
		BotToken:  botToken,
		ChatID:    chatID,
		IsEnabled: isEnabled,
	}

	err := s.repo.Upsert(settings)
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (s *Service) DeleteSettings(tenantID string) error {
	return s.repo.Delete(tenantID)
}

// SendOTP generates and sends OTP to Telegram group
func (s *Service) SendOTP(adminID, adminName, adminEmail string) error {
	// Get tenant ID for this admin
	tenantID, err := s.repo.GetTenantIDByAdminID(adminID)
	if err != nil {
		return errors.New("admin not found")
	}

	// Get telegram settings for this tenant
	settings, err := s.repo.GetByTenantID(tenantID)
	if err != nil {
		return errors.New("telegram notification not configured")
	}

	if !settings.IsEnabled {
		return errors.New("telegram notification is disabled")
	}

	// Create OTP
	otp, err := s.repo.CreateOTP(adminID)
	if err != nil {
		return errors.New("failed to create OTP")
	}

	// Send OTP via Telegram
	message := fmt.Sprintf("🔐 *OTP Login Request*\n\n"+
		"Admin: %s\n"+
		"Email: %s\n"+
		"OTP Code: `%s`\n\n"+
		"⏰ Valid for 5 minutes",
		adminName, adminEmail, otp.OTPCode)

	err = s.sendTelegramMessage(settings.BotToken, settings.ChatID, message)
	if err != nil {
		return errors.New("failed to send OTP via Telegram")
	}

	return nil
}

// VerifyOTP verifies the OTP code
func (s *Service) VerifyOTP(adminID, otpCode string) (bool, error) {
	return s.repo.VerifyOTP(adminID, otpCode)
}

// TestConnection tests the Telegram bot connection
func (s *Service) TestConnection(botToken, chatID string) error {
	message := "✅ *Connection Test Successful*\n\nYour Telegram notification is configured correctly!"
	return s.sendTelegramMessage(botToken, chatID, message)
}

// sendTelegramMessage sends a message via Telegram Bot API
func (s *Service) sendTelegramMessage(botToken, chatID, message string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)

	payload := map[string]interface{}{
		"chat_id":    chatID,
		"text":       message,
		"parse_mode": "Markdown",
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram API returned status %d", resp.StatusCode)
	}

	return nil
}

// CleanupExpiredOTPs removes expired OTPs
func (s *Service) CleanupExpiredOTPs() error {
	return s.repo.CleanupExpiredOTPs()
}
