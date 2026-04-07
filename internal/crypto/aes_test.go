package crypto

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	return key
}

func TestEncryptDecrypt(t *testing.T) {
	enc, err := NewEncryptorFromKey(testKey(t))
	if err != nil {
		t.Fatal(err)
	}

	plaintext := []byte("DATABASE_URL=postgres://localhost/mydb")
	ciphertext, nonce, err := enc.Encrypt(plaintext)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(plaintext, ciphertext) {
		t.Fatal("ciphertext must differ from plaintext")
	}

	decrypted, err := enc.Decrypt(ciphertext, nonce)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(plaintext, decrypted) {
		t.Fatalf("expected %q, got %q", plaintext, decrypted)
	}
}

func TestEncryptProducesDifferentNonces(t *testing.T) {
	enc, err := NewEncryptorFromKey(testKey(t))
	if err != nil {
		t.Fatal(err)
	}

	_, nonce1, _ := enc.Encrypt([]byte("test"))
	_, nonce2, _ := enc.Encrypt([]byte("test"))

	if bytes.Equal(nonce1, nonce2) {
		t.Fatal("nonces must be unique per encryption")
	}
}

func TestDecryptWithWrongKey(t *testing.T) {
	enc1, _ := NewEncryptorFromKey(testKey(t))
	enc2, _ := NewEncryptorFromKey(testKey(t))

	ciphertext, nonce, _ := enc1.Encrypt([]byte("secret"))
	_, err := enc2.Decrypt(ciphertext, nonce)
	if err == nil {
		t.Fatal("decryption with wrong key must fail")
	}
}

func TestNewEncryptorFromFile(t *testing.T) {
	key := testKey(t)
	dir := t.TempDir()
	keyFile := filepath.Join(dir, "test.key")
	if err := os.WriteFile(keyFile, key, 0600); err != nil {
		t.Fatal(err)
	}

	enc, err := NewEncryptor(keyFile)
	if err != nil {
		t.Fatal(err)
	}

	ciphertext, nonce, err := enc.Encrypt([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}

	decrypted, err := enc.Decrypt(ciphertext, nonce)
	if err != nil {
		t.Fatal(err)
	}
	if string(decrypted) != "hello" {
		t.Fatalf("expected 'hello', got %q", decrypted)
	}
}

func TestNewEncryptorInvalidKeySize(t *testing.T) {
	_, err := NewEncryptorFromKey([]byte("short"))
	if err == nil {
		t.Fatal("must reject key shorter than 32 bytes")
	}
}

func TestNewEncryptorFileMissing(t *testing.T) {
	_, err := NewEncryptor("/nonexistent/key.file")
	if err == nil {
		t.Fatal("must fail on missing file")
	}
}
