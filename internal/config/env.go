package config

import (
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
	GoogleClientID        string
	GoogleClientSecret    string
}

func Load() *Config {
	return &Config{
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
		GoogleClientID:        getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:    getEnv("GOOGLE_CLIENT_SECRET", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
