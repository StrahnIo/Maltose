package encryption

import (
	"crypto/rand"
	"fmt"
	"io"

	"github.com/leviackerman/maltose/internal/crypto"
	"golang.org/x/crypto/chacha20poly1305"
)

// Ensure interface compliance.
var _ crypto.Encryptor = (*ChaCha20Encryptor)(nil)

// ChaCha20Encryptor implements crypto.Encryptor for ChaCha20-Poly1305.
type ChaCha20Encryptor struct{}

// NewChaCha20 creates a new ChaCha20-Poly1305 encryptor.
func NewChaCha20() *ChaCha20Encryptor {
	return &ChaCha20Encryptor{}
}

// Encrypt encrypts plaintext using ChaCha20-Poly1305.
// key must be 32 bytes (256 bits).
// Returns nonce || ciphertext || tag.
func (e *ChaCha20Encryptor) Encrypt(plaintext, key, additionalData []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: chacha20-poly1305 requires 32-byte key, got %d", crypto.ErrInvalidKey, len(key))
	}

	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrEncryptionFailed, err)
	}

	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrEncryptionFailed, err)
	}

	ciphertext := aead.Seal(nil, nonce, plaintext, additionalData)
	return append(nonce, ciphertext...), nil
}

// Decrypt decrypts ciphertext using ChaCha20-Poly1305 (XChaCha20).
// key must be 32 bytes.
// Expects ciphertext in format: nonce || ciphertext || tag.
func (e *ChaCha20Encryptor) Decrypt(ciphertext, key, additionalData []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: chacha20-poly1305 requires 32-byte key, got %d", crypto.ErrInvalidKey, len(key))
	}

	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrDecryptionFailed, err)
	}

	nonceSize := chacha20poly1305.NonceSizeX
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("%w: ciphertext too short", crypto.ErrDecryptionFailed)
	}

	nonce, sealed := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aead.Open(nil, nonce, sealed, additionalData)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrDecryptionFailed, err)
	}

	return plaintext, nil
}

// Algorithm returns the encryption algorithm identifier.
func (e *ChaCha20Encryptor) Algorithm() crypto.EncryptionAlgorithm {
	return crypto.ChaCha20Poly1305
}
