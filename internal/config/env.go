package config

import (
	"fmt"
	"log"
	"os"
)

type Config struct {
	DatabaseURL           string
	RedisURL              string
	JWTSecret             string
	CORSOrigins           string
	Port                  string
	WhatsAppVerifyToken   string
	WaSenderWebhookSecret string
	WaSenderAPIKey        string
	FrontendURL           string
	FacebookAppID         string
	FacebookAppSecret     string
	OpenAIAPIKey          string
	WAHABaseURL           string
	WAHAAPIKey            string
	BackendURL            string
	GoogleClientID        string
	GoogleClientSecret    string
	GoogleSigninClientID  string
}

func Load() (*Config, error) {
	cfg := &Config{
		DatabaseURL:           getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/chat?sslmode=disable"),
		RedisURL:              getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:             getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		CORSOrigins:           getEnv("CORS_ORIGINS", "http://localhost:3000"),
		Port:                  getEnv("PORT", "3001"),
		WhatsAppVerifyToken:   getEnv("WHATSAPP_VERIFY_TOKEN", ""),
		WaSenderWebhookSecret: getEnv("WASENDER_WEBHOOK_SECRET", ""),
		WaSenderAPIKey:        getEnv("WASENDER_API_KEY", ""),
		FrontendURL:           getEnv("FRONTEND_URL", "http://localhost:3000"),
		FacebookAppID:         getEnv("FACEBOOK_APP_ID", ""),
		FacebookAppSecret:     getEnv("FACEBOOK_APP_SECRET", ""),
		OpenAIAPIKey:          getEnv("OPENAI_API_KEY", ""),
		WAHABaseURL:           getEnv("WAHA_BASE_URL", "http://localhost:3000"),
		WAHAAPIKey:            getEnv("WAHA_API_KEY", ""),
		BackendURL:            getEnv("BACKEND_URL", ""),
		GoogleClientID:        getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:    getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleSigninClientID:  getEnv("GOOGLE_SIGNIN_CLIENT_ID", ""),
	}

	// Validate critical configuration
	if cfg.JWTSecret == "" || cfg.JWTSecret == "your-super-secret-jwt-key-change-in-production" {
		return nil, fmt.Errorf("JWT_SECRET must be set to a secure value (do not use default)")
	}
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL must be set")
	}
	if cfg.DatabaseURL == "postgres://postgres:postgres@localhost:5432/chat?sslmode=disable" {
		log.Println("[WARN] Using default DATABASE_URL — not suitable for production")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
