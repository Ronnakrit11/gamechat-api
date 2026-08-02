package publicapi

import (
	"database/sql"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/integration"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// rateBucket tracks request counts per API key per minute window.
type rateBucket struct {
	count    int
	windowAt time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*rateBucket
}

var globalRL = &rateLimiter{buckets: make(map[string]*rateBucket)}

func (rl *rateLimiter) allow(keyID string, limit int) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, ok := rl.buckets[keyID]
	if !ok || now.Sub(b.windowAt) > time.Minute {
		rl.buckets[keyID] = &rateBucket{count: 1, windowAt: now}
		return true
	}
	b.count++
	return b.count <= limit
}

// PublicAPIKeyAuth authenticates using X-API-Key, checks scope, enforces rate limit.
func PublicAPIKeyAuth(repo *integration.Repository, requiredScope string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			apiKey = c.Get("Authorization")
			apiKey = strings.TrimPrefix(apiKey, "Bearer ")
		}

		if apiKey == "" || len(apiKey) < 12 {
			return respondError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid API key. Provide X-API-Key header.")
		}

		prefix := apiKey[:12]
		keyRecord, err := repo.GetAPIKeyByPrefix(prefix)
		if err != nil {
			if err == sql.ErrNoRows {
				return respondError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Invalid API key.")
			}
			return respondError(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify API key.")
		}

		// Verify full hash
		if integration.HashAPIKey(apiKey) != keyRecord.APIKeyHash {
			return respondError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Invalid API key.")
		}

		// Check scope
		if requiredScope != "" && !hasScope(keyRecord.Scopes, requiredScope) {
			return respondError(c, fiber.StatusForbidden, "FORBIDDEN", "API key does not have scope: "+requiredScope)
		}

		// Rate limit (default 100 if not set via DB)
		rateLimit := 100
		// The rate_limit column was added; we read it from Locals if available
		// For now use default; we'll enhance when we update the model

		if !globalRL.allow(keyRecord.ID, rateLimit) {
			return respondError(c, fiber.StatusTooManyRequests, "RATE_LIMIT", "Rate limit exceeded. Try again later.")
		}

		// Update last used (fire-and-forget)
		go func() { _ = repo.UpdateAPIKeyLastUsed(keyRecord.ID) }()

		// Inject context
		c.Locals("tenantId", keyRecord.TenantID)
		c.Locals("apiKeyId", keyRecord.ID)
		c.Locals("apiKeyName", keyRecord.KeyName)

		return c.Next()
	}
}

func hasScope(scopes []string, required string) bool {
	for _, s := range scopes {
		if s == required || s == "*" {
			return true
		}
		// Support "patients:read" matching "patients:read" or "patients:write" matching "patients:write"
		// Also support "patients" matching "patients:read" and "patients:write"
		if !strings.Contains(s, ":") && strings.HasPrefix(required, s+":") {
			return true
		}
	}
	return false
}

// AuditLogger logs every API request to api_request_logs table.
func AuditLogger(db *storage.Postgres) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Continue to handler
		err := c.Next()

		// Log after response
		go func() {
			tenantID, _ := c.Locals("tenantId").(string)
			apiKeyID, _ := c.Locals("apiKeyId").(string)
			if tenantID == "" || apiKeyID == "" {
				return
			}
			dur := time.Since(start).Milliseconds()
			query := `INSERT INTO api_request_logs (id, tenant_id, api_key_id, method, path, status_code, duration_ms, ip_address, user_agent, created_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())`
			_, _ = db.DB.Exec(query,
				uuid.New().String(), tenantID, apiKeyID,
				c.Method(), c.Path(), c.Response().StatusCode(), dur,
				c.IP(), c.Get("User-Agent"),
			)
		}()

		return err
	}
}

// ScopeGate is a lightweight middleware that checks a specific scope on the already-authenticated key.
// Use this inside route groups that already passed PublicAPIKeyAuth.
func ScopeGate(repo *integration.Repository, scope string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			apiKey = strings.TrimPrefix(c.Get("Authorization"), "Bearer ")
		}
		if len(apiKey) < 12 {
			return respondForbidden(c, "Missing API key")
		}
		prefix := apiKey[:12]
		keyRecord, err := repo.GetAPIKeyByPrefix(prefix)
		if err != nil {
			return respondForbidden(c, "Invalid API key")
		}
		if !hasScope(keyRecord.Scopes, scope) {
			return respondForbidden(c, "API key does not have scope: "+scope)
		}
		return c.Next()
	}
}
