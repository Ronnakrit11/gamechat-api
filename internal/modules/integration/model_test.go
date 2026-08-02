package integration

import (
	"strings"
	"testing"
)

func TestGenerateAPIKey(t *testing.T) {
	plaintext, hash, prefix, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	// Key should start with "clsk_"
	if !strings.HasPrefix(plaintext, "clsk_") {
		t.Fatalf("expected key to start with 'clsk_', got %s", plaintext)
	}

	// Key should be 69 chars: "clsk_" (5) + 64 hex chars
	if len(plaintext) != 69 {
		t.Fatalf("expected key length 69, got %d", len(plaintext))
	}

	// Hash should be 64 hex chars (SHA-256)
	if len(hash) != 64 {
		t.Fatalf("expected hash length 64, got %d", len(hash))
	}

	// Prefix should be first 12 chars
	if prefix != plaintext[:12] {
		t.Fatalf("expected prefix %s, got %s", plaintext[:12], prefix)
	}

	// HashAPIKey should match
	if HashAPIKey(plaintext) != hash {
		t.Fatal("HashAPIKey does not match generated hash")
	}
}

func TestGenerateAPIKey_Uniqueness(t *testing.T) {
	k1, _, _, _ := GenerateAPIKey()
	k2, _, _, _ := GenerateAPIKey()
	if k1 == k2 {
		t.Fatal("two generated keys should be different")
	}
}

func TestHashAPIKey(t *testing.T) {
	key := "clsk_test1234567890abcdef"
	h1 := HashAPIKey(key)
	h2 := HashAPIKey(key)

	if h1 != h2 {
		t.Fatal("same key should produce same hash")
	}
	if h1 == HashAPIKey("clsk_different_key") {
		t.Fatal("different keys should produce different hashes")
	}
}
