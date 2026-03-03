package encryption

import (
	"bytes"
	"testing"

	"github.com/leviackerman/maltose/internal/crypto"
)

func TestAES256GCM_EncryptDecrypt(t *testing.T) {
	e := NewAES256GCM()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	plaintext := []byte("hello, maltose encryption")
	aad := []byte("additional data")

	ciphertext, err := e.Encrypt(plaintext, key, aad)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	decrypted, err := e.Decrypt(ciphertext, key, aad)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted text mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestAES256GCM_WrongKey(t *testing.T) {
	e := NewAES256GCM()
	key := make([]byte, 32)
	plaintext := []byte("test data")

	ciphertext, err := e.Encrypt(plaintext, key, nil)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	wrongKey := make([]byte, 32)
	wrongKey[0] = 0xFF
	_, err = e.Decrypt(ciphertext, wrongKey, nil)
	if err == nil {
		t.Fatal("expected decryption error with wrong key, got nil")
	}
}

func TestAES256GCM_InvalidKeySize(t *testing.T) {
	e := NewAES256GCM()
	_, err := e.Encrypt([]byte("data"), []byte("short-key"), nil)
	if err == nil {
		t.Fatal("expected error with short key, got nil")
	}
}

func TestAES256GCM_Algorithm(t *testing.T) {
	e := NewAES256GCM()
	if e.Algorithm() != crypto.AES256GCM {
		t.Fatalf("expected AES256GCM, got %s", e.Algorithm())
	}
}

func TestChaCha20_EncryptDecrypt(t *testing.T) {
	e := NewChaCha20()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	plaintext := []byte("hello, chacha20 maltose")
	aad := []byte("aad data")

	ciphertext, err := e.Encrypt(plaintext, key, aad)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	decrypted, err := e.Decrypt(ciphertext, key, aad)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted text mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestChaCha20_WrongKey(t *testing.T) {
	e := NewChaCha20()
	key := make([]byte, 32)
	plaintext := []byte("test data")

	ciphertext, err := e.Encrypt(plaintext, key, nil)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	wrongKey := make([]byte, 32)
	wrongKey[0] = 0xFF
	_, err = e.Decrypt(ciphertext, wrongKey, nil)
	if err == nil {
		t.Fatal("expected decryption error with wrong key, got nil")
	}
}

func TestChaCha20_Algorithm(t *testing.T) {
	e := NewChaCha20()
	if e.Algorithm() != crypto.ChaCha20Poly1305 {
		t.Fatalf("expected ChaCha20Poly1305, got %s", e.Algorithm())
	}
}

func TestTwoFish_EncryptDecrypt(t *testing.T) {
	e := NewTwoFish()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	plaintext := []byte("hello, twofish maltose")

	ciphertext, err := e.Encrypt(plaintext, key, nil)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	decrypted, err := e.Decrypt(ciphertext, key, nil)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted text mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestTwoFish_Algorithm(t *testing.T) {
	e := NewTwoFish()
	if e.Algorithm() != crypto.TwoFish {
		t.Fatalf("expected TwoFish, got %s", e.Algorithm())
	}
}

func TestNewEncryptor(t *testing.T) {
	tests := []struct {
		alg crypto.EncryptionAlgorithm
	}{
		{crypto.AES256GCM},
		{crypto.ChaCha20Poly1305},
		{crypto.TwoFish},
	}
	for _, tt := range tests {
		e, err := NewEncryptor(tt.alg)
		if err != nil {
			t.Fatalf("NewEncryptor(%s) failed: %v", tt.alg, err)
		}
		if e.Algorithm() != tt.alg {
			t.Fatalf("expected algorithm %s, got %s", tt.alg, e.Algorithm())
		}
	}
}

func TestNewEncryptor_Unknown(t *testing.T) {
	_, err := NewEncryptor(crypto.EncryptionAlgorithm(99))
	if err == nil {
		t.Fatal("expected error for unknown algorithm, got nil")
	}
}

func TestEncryptDecrypt_RoundTrip_AllAlgorithms(t *testing.T) {
	plaintext := []byte("the quick brown fox jumps over the lazy dog")
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	aad := []byte("aad")

	algorithms := []crypto.EncryptionAlgorithm{
		crypto.AES256GCM,
		crypto.ChaCha20Poly1305,
		crypto.TwoFish,
	}

	for _, alg := range algorithms {
		e, err := NewEncryptor(alg)
		if err != nil {
			t.Fatalf("NewEncryptor(%s) failed: %v", alg, err)
		}

		ciphertext, err := e.Encrypt(plaintext, key, aad)
		if err != nil {
			t.Fatalf("%s Encrypt failed: %v", alg, err)
		}

		decrypted, err := e.Decrypt(ciphertext, key, aad)
		if err != nil {
			t.Fatalf("%s Decrypt failed: %v", alg, err)
		}

		if !bytes.Equal(decrypted, plaintext) {
			t.Fatalf("%s round-trip mismatch: got %q, want %q", alg, decrypted, plaintext)
		}
	}
}
