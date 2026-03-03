package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"

	"github.com/leviackerman/maltose/internal/crypto"
)

// Ensure interface compliance.
var _ crypto.Encryptor = (*AES256GCMEncryptor)(nil)

// AES256GCMEncryptor implements crypto.Encryptor for AES-256-GCM.
// Uses hardware-accelerated AES-NI when available.
type AES256GCMEncryptor struct{}

// NewAES256GCM creates a new AES-256-GCM encryptor.
func NewAES256GCM() *AES256GCMEncryptor {
	return &AES256GCMEncryptor{}
}

// Encrypt encrypts plaintext using AES-256-GCM.
// key must be 32 bytes (256 bits).
// additionalData is optional AAD.
// Returns nonce || ciphertext || tag.
func (e *AES256GCMEncryptor) Encrypt(plaintext, key, additionalData []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: aes-256-gcm requires 32-byte key, got %d", crypto.ErrInvalidKey, len(key))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrEncryptionFailed, err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrEncryptionFailed, err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrEncryptionFailed, err)
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, additionalData)
	return append(nonce, ciphertext...), nil
}

// Decrypt decrypts ciphertext using AES-256-GCM.
// key must be 32 bytes.
// Expects ciphertext in format: nonce || ciphertext || tag.
func (e *AES256GCMEncryptor) Decrypt(ciphertext, key, additionalData []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: aes-256-gcm requires 32-byte key, got %d", crypto.ErrInvalidKey, len(key))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrDecryptionFailed, err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrDecryptionFailed, err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("%w: ciphertext too short", crypto.ErrDecryptionFailed)
	}

	nonce, sealed := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, sealed, additionalData)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrDecryptionFailed, err)
	}

	return plaintext, nil
}

// Algorithm returns the encryption algorithm identifier.
func (e *AES256GCMEncryptor) Algorithm() crypto.EncryptionAlgorithm {
	return crypto.AES256GCM
}
