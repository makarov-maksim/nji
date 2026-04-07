package service

import (
	"bytes"
	"crypto/rand"
	"testing"

	"lp.ag-media.ru/internal/crypto"
)

func testEncryptor(t *testing.T) *crypto.Encryptor {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	enc, err := crypto.NewEncryptorFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return enc
}

// TestEncryptorRoundtrip verifies that the Encryptor used by EnvVarService
// correctly round-trips plaintext through encrypt and decrypt.
func TestEncryptorRoundtrip(t *testing.T) {
	enc := testEncryptor(t)

	testCases := []struct {
		name      string
		plaintext string
	}{
		{"simple value", "DATABASE_URL=postgres://localhost/mydb"},
		{"empty value", ""},
		{"special chars", "p@$$w0rd!#%^&*()"},
		{"unicode", "ключ=значение"},
		{"long value", string(make([]byte, 4096))},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ciphertext, nonce, err := enc.Encrypt([]byte(tc.plaintext))
			if err != nil {
				t.Fatalf("encrypt error: %v", err)
			}

			decrypted, err := enc.Decrypt(ciphertext, nonce)
			if err != nil {
				t.Fatalf("decrypt error: %v", err)
			}

			if string(decrypted) != tc.plaintext {
				t.Errorf("roundtrip mismatch: got %q, want %q", decrypted, tc.plaintext)
			}
		})
	}
}

// TestEncryptorDifferentCiphertexts verifies that encrypting the same value
// twice produces different ciphertexts (due to random nonces).
func TestEncryptorDifferentCiphertexts(t *testing.T) {
	enc := testEncryptor(t)

	plaintext := []byte("SECRET_KEY=abc123")

	ct1, nonce1, err := enc.Encrypt(plaintext)
	if err != nil {
		t.Fatal(err)
	}

	ct2, nonce2, err := enc.Encrypt(plaintext)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(nonce1, nonce2) {
		t.Error("nonces must differ between encryptions")
	}

	if bytes.Equal(ct1, ct2) {
		t.Error("ciphertexts must differ between encryptions (different nonces)")
	}

	// Both should still decrypt to the same value.
	dec1, err := enc.Decrypt(ct1, nonce1)
	if err != nil {
		t.Fatal(err)
	}
	dec2, err := enc.Decrypt(ct2, nonce2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dec1, dec2) {
		t.Error("both ciphertexts must decrypt to the same plaintext")
	}
}

// TestEnvVarServiceNewCreation verifies that NewEnvVarService does not panic
// when given a nil repo (service-level construction test without DB).
func TestEnvVarServiceNewCreation(t *testing.T) {
	enc := testEncryptor(t)
	svc := NewEnvVarService(nil, enc)
	if svc == nil {
		t.Fatal("NewEnvVarService returned nil")
	}
	if svc.encryptor == nil {
		t.Error("encryptor must be set")
	}
}
