package crypto

import (
	"bytes"
	"crypto/rand"
	"testing"
)

func generateTestKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := generateTestKey(t)
	plaintext := "Hello, World!"

	ciphertext, err := Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	if len(ciphertext) == 0 {
		t.Fatal("expected non-empty ciphertext")
	}

	decrypted, err := Decrypt(ciphertext, key)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("got %q, want %q", decrypted, plaintext)
	}
}

func TestDifferentCiphertextsForSamePlaintext(t *testing.T) {
	key := generateTestKey(t)
	plaintext := "same text"

	ct1, err := Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("Encrypt 1: %v", err)
	}

	ct2, err := Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("Encrypt 2: %v", err)
	}

	if bytes.Equal(ct1, ct2) {
		t.Error("two encryptions of same plaintext should produce different ciphertext (random nonce)")
	}

	// Both should still decrypt correctly
	d1, _ := Decrypt(ct1, key)
	d2, _ := Decrypt(ct2, key)
	if d1 != plaintext || d2 != plaintext {
		t.Error("both ciphertexts should decrypt to original plaintext")
	}
}

func TestDecryptWithWrongKey(t *testing.T) {
	key1 := generateTestKey(t)
	key2 := generateTestKey(t)

	ciphertext, err := Encrypt("secret", key1)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	_, err = Decrypt(ciphertext, key2)
	if err == nil {
		t.Error("expected error when decrypting with wrong key")
	}
}

func TestEmptyStringHandling(t *testing.T) {
	key := generateTestKey(t)

	// Encrypt empty string should return nil
	ciphertext, err := Encrypt("", key)
	if err != nil {
		t.Fatalf("Encrypt empty: %v", err)
	}
	if ciphertext != nil {
		t.Errorf("expected nil ciphertext for empty string, got %d bytes", len(ciphertext))
	}

	// Decrypt nil should return empty string
	decrypted, err := Decrypt(nil, key)
	if err != nil {
		t.Fatalf("Decrypt nil: %v", err)
	}
	if decrypted != "" {
		t.Errorf("expected empty string, got %q", decrypted)
	}

	// Decrypt empty slice should return empty string
	decrypted, err = Decrypt([]byte{}, key)
	if err != nil {
		t.Fatalf("Decrypt empty: %v", err)
	}
	if decrypted != "" {
		t.Errorf("expected empty string, got %q", decrypted)
	}
}

func TestRussianTextRoundTrip(t *testing.T) {
	key := generateTestKey(t)
	plaintext := "Иванов Иван Иванович, г. Москва, ул. Пушкина д.10"

	ciphertext, err := Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	decrypted, err := Decrypt(ciphertext, key)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("got %q, want %q", decrypted, plaintext)
	}
}

func TestCiphertextTooShort(t *testing.T) {
	key := generateTestKey(t)

	// Ciphertext shorter than nonce size (12 bytes) should fail
	_, err := Decrypt([]byte{1, 2, 3}, key)
	if err == nil {
		t.Error("expected error for too-short ciphertext")
	}
}
