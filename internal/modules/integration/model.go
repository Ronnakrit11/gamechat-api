package integration

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// --- API Key ---

type APIKey struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenantId"`
	KeyName    string     `json:"keyName"`
	APIKeyHash string     `json:"-"`
	KeyPrefix  string     `json:"keyPrefix"`
	Scopes     []string   `json:"scopes"`
	IsActive   bool       `json:"isActive"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

const apiKeyPrefix = "clsk_"

// GenerateAPIKey creates a new random API key with prefix "clsk_".
// Returns (plaintext key, SHA-256 hash, 12-char prefix for lookup).
func GenerateAPIKey() (plaintext, hash, prefix string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", "", fmt.Errorf("generate api key: %w", err)
	}
	plaintext = apiKeyPrefix + hex.EncodeToString(b)
	h := sha256.Sum256([]byte(plaintext))
	hash = hex.EncodeToString(h[:])
	prefix = plaintext[:12]
	return plaintext, hash, prefix, nil
}

// HashAPIKey returns the SHA-256 hex hash for a plaintext key.
func HashAPIKey(plaintext string) string {
	h := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(h[:])
}

// --- LIS Lab Result ---

type LabResult struct {
	ID           string          `json:"id"`
	TenantID     string          `json:"tenantId"`
	ExternalID   string          `json:"externalId"`
	PatientHN    string          `json:"patientHn"`
	PatientID    string          `json:"patientId,omitempty"`
	VisitID      string          `json:"visitId,omitempty"`
	OrderNumber  string          `json:"orderNumber,omitempty"`
	TestCode     string          `json:"testCode,omitempty"`
	TestName     string          `json:"testName"`
	TestCategory string          `json:"testCategory"`
	ResultValue  string          `json:"resultValue"`
	ResultUnit   string          `json:"resultUnit"`
	NormalRange  string          `json:"normalRange"`
	IsAbnormal   bool            `json:"isAbnormal"`
	Status       string          `json:"status"`
	PerformedAt  *time.Time      `json:"performedAt,omitempty"`
	ReportedBy   string          `json:"reportedBy,omitempty"`
	RawData      json.RawMessage `json:"rawData,omitempty"`
	SyncedToOPD  bool            `json:"syncedToOpd"`
	CreatedAt    time.Time       `json:"createdAt"`
	UpdatedAt    time.Time       `json:"updatedAt"`
}

// --- PACS Study ---

type PACSStudy struct {
	ID               string          `json:"id"`
	TenantID         string          `json:"tenantId"`
	ExternalID       string          `json:"externalId"`
	PatientHN        string          `json:"patientHn"`
	PatientID        string          `json:"patientId,omitempty"`
	VisitID          string          `json:"visitId,omitempty"`
	AccessionNumber  string          `json:"accessionNumber,omitempty"`
	StudyType        string          `json:"studyType"`
	StudyDescription string          `json:"studyDescription"`
	BodyPart         string          `json:"bodyPart,omitempty"`
	Findings         string          `json:"findings"`
	Impression       string          `json:"impression"`
	RadiologistName  string          `json:"radiologistName,omitempty"`
	PerformedAt      *time.Time      `json:"performedAt,omitempty"`
	Status           string          `json:"status"`
	ViewerURL        string          `json:"viewerUrl,omitempty"`
	ImageURLs        []string        `json:"imageUrls"`
	RawData          json.RawMessage `json:"rawData,omitempty"`
	SyncedToOPD      bool            `json:"syncedToOpd"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
}
