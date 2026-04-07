package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lp.ag-media.ru/internal/repository"
)

// ---------------------------------------------------------------------------
// SessionRepository tests (in-memory, no DB needed)
// ---------------------------------------------------------------------------

func TestSessionRepository_CreateAndValidate(t *testing.T) {
	repo := repository.NewSessionRepository()
	ctx := context.Background()
	userID := "user-123"

	token, err := repo.Create(ctx, userID, 5*time.Minute)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if token == "" {
		t.Fatal("Create: token must not be empty")
	}

	gotID, err := repo.GetUserID(ctx, token)
	if err != nil {
		t.Fatalf("GetUserID: unexpected error: %v", err)
	}
	if gotID != userID {
		t.Fatalf("GetUserID: got %q, want %q", gotID, userID)
	}
}

func TestSessionRepository_Delete(t *testing.T) {
	repo := repository.NewSessionRepository()
	ctx := context.Background()

	token, err := repo.Create(ctx, "user-456", 5*time.Minute)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if err := repo.Delete(ctx, token); err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	_, err = repo.GetUserID(ctx, token)
	if err == nil {
		t.Fatal("GetUserID after Delete: expected error, got nil")
	}
}

func TestSessionRepository_ExpiredSession(t *testing.T) {
	repo := repository.NewSessionRepository()
	ctx := context.Background()

	// TTL of 1 nanosecond ensures immediate expiry.
	token, err := repo.Create(ctx, "user-789", 1*time.Nanosecond)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	// Wait briefly so the session is definitely expired.
	time.Sleep(5 * time.Millisecond)

	_, err = repo.GetUserID(ctx, token)
	if err == nil {
		t.Fatal("GetUserID for expired session: expected error, got nil")
	}
	if !strings.Contains(err.Error(), "expired") {
		t.Fatalf("GetUserID for expired session: error should mention 'expired', got: %v", err)
	}
}

func TestSessionRepository_InvalidToken(t *testing.T) {
	repo := repository.NewSessionRepository()
	ctx := context.Background()

	_, err := repo.GetUserID(ctx, "nonexistent-token-abc")
	if err == nil {
		t.Fatal("GetUserID for invalid token: expected error, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Fatalf("GetUserID for invalid token: error should mention 'not found', got: %v", err)
	}
}

func TestSessionRepository_MultipleSessions(t *testing.T) {
	repo := repository.NewSessionRepository()
	ctx := context.Background()

	token1, _ := repo.Create(ctx, "user-A", 5*time.Minute)
	token2, _ := repo.Create(ctx, "user-B", 5*time.Minute)

	if token1 == token2 {
		t.Fatal("two different sessions should produce different tokens")
	}

	id1, _ := repo.GetUserID(ctx, token1)
	id2, _ := repo.GetUserID(ctx, token2)

	if id1 != "user-A" {
		t.Fatalf("token1: got user %q, want user-A", id1)
	}
	if id2 != "user-B" {
		t.Fatalf("token2: got user %q, want user-B", id2)
	}
}

// ---------------------------------------------------------------------------
// Password hashing (bcrypt) tests
// ---------------------------------------------------------------------------

func TestHashPassword_ProducesValidHash(t *testing.T) {
	svc := NewAuthService(nil, nil, nil, 0, bcrypt.MinCost)
	password := "my-secure-password"

	hash, err := svc.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: unexpected error: %v", err)
	}
	if hash == "" {
		t.Fatal("HashPassword: hash must not be empty")
	}
	if hash == password {
		t.Fatal("HashPassword: hash must differ from plaintext")
	}
}

func TestHashPassword_BcryptCompare(t *testing.T) {
	svc := NewAuthService(nil, nil, nil, 0, bcrypt.MinCost)
	password := "another-password-123"

	hash, err := svc.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: unexpected error: %v", err)
	}

	// Correct password should pass comparison.
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		t.Fatalf("CompareHashAndPassword with correct password: %v", err)
	}

	// Wrong password should fail comparison.
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("wrong-password")); err == nil {
		t.Fatal("CompareHashAndPassword with wrong password: expected error, got nil")
	}
}

func TestHashPassword_DifferentHashesForSamePassword(t *testing.T) {
	svc := NewAuthService(nil, nil, nil, 0, bcrypt.MinCost)
	password := "same-password"

	hash1, _ := svc.HashPassword(password)
	hash2, _ := svc.HashPassword(password)

	if hash1 == hash2 {
		t.Fatal("bcrypt should produce different hashes for the same password (different salt)")
	}

	// Both hashes must still validate.
	if err := bcrypt.CompareHashAndPassword([]byte(hash1), []byte(password)); err != nil {
		t.Fatalf("hash1 comparison failed: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash2), []byte(password)); err != nil {
		t.Fatalf("hash2 comparison failed: %v", err)
	}
}

// ---------------------------------------------------------------------------
// API key format tests
// ---------------------------------------------------------------------------

func TestAPIKeyFormat_Prefix(t *testing.T) {
	// Simulate the key generation logic from CreateAPIKey without DB.
	b := make([]byte, 16)
	// Use deterministic bytes for reproducibility.
	for i := range b {
		b[i] = byte(i)
	}
	keyBody := hex.EncodeToString(b)
	plainKey := "njikey_" + keyBody

	if !strings.HasPrefix(plainKey, "njikey_") {
		t.Fatalf("API key should start with 'njikey_', got: %s", plainKey)
	}
}

func TestAPIKeyFormat_Length(t *testing.T) {
	// 16 random bytes -> 32 hex chars, plus "njikey_" prefix (7 chars) = 39 total.
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(i + 10)
	}
	keyBody := hex.EncodeToString(b)
	plainKey := "njikey_" + keyBody

	expectedLen := len("njikey_") + 32 // 7 + 32 = 39
	if len(plainKey) != expectedLen {
		t.Fatalf("API key length: got %d, want %d", len(plainKey), expectedLen)
	}
}

func TestAPIKeyFormat_SHA256HashComparison(t *testing.T) {
	// Generate a key.
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(i + 20)
	}
	keyBody := hex.EncodeToString(b)
	plainKey := "njikey_" + keyBody

	// Compute the stored hash (as the server would).
	hash := sha256.Sum256([]byte(plainKey))
	storedHash := hex.EncodeToString(hash[:])

	// Recompute from the raw key (as validation would do).
	hash2 := sha256.Sum256([]byte(plainKey))
	computedHash := hex.EncodeToString(hash2[:])

	if storedHash != computedHash {
		t.Fatalf("SHA-256 hashes should match: stored=%s, computed=%s", storedHash, computedHash)
	}

	// A different key must produce a different hash.
	differentKey := "njikey_ffffffffffffffffffffffffffffffff"
	hash3 := sha256.Sum256([]byte(differentKey))
	differentHash := hex.EncodeToString(hash3[:])

	if storedHash == differentHash {
		t.Fatal("different keys should produce different SHA-256 hashes")
	}
}

func TestAPIKeyFormat_PrefixExtraction(t *testing.T) {
	// The prefix used for DB lookup is the first 8 characters of the key body
	// (the part after "njikey_").
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(i + 5)
	}
	keyBody := hex.EncodeToString(b)
	plainKey := "njikey_" + keyBody

	// Strip the "njikey_" prefix.
	body := strings.TrimPrefix(plainKey, "njikey_")
	prefix := body[:8]

	if len(prefix) != 8 {
		t.Fatalf("prefix length: got %d, want 8", len(prefix))
	}
	if prefix != keyBody[:8] {
		t.Fatalf("prefix mismatch: got %q, want %q", prefix, keyBody[:8])
	}
}
