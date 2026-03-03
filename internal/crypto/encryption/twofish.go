package encryption

import (
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"

	"github.com/leviackerman/maltose/internal/crypto"
	"golang.org/x/crypto/twofish"
)

// Ensure interface compliance.
var _ crypto.Encryptor = (*TwoFishEncryptor)(nil)

// TwoFishEncryptor implements crypto.Encryptor for TwoFish-256 in GCM mode.
type TwoFishEncryptor struct{}

// NewTwoFish creates a new TwoFish-256 encryptor.
func NewTwoFish() *TwoFishEncryptor {
	return &TwoFishEncryptor{}
}

// Encrypt encrypts plaintext using TwoFish-256 in GCM mode.
// key must be 32 bytes (256 bits).
// Returns nonce || ciphertext || tag.
func (e *TwoFishEncryptor) Encrypt(plaintext, key, additionalData []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: twofish-256 requires 32-byte key, got %d", crypto.ErrInvalidKey, len(key))
	}

	block, err := twofish.NewCipher(key)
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

// Decrypt decrypts ciphertext using TwoFish-256 in GCM mode.
// key must be 32 bytes.
// Expects ciphertext in format: nonce || ciphertext || tag.
func (e *TwoFishEncryptor) Decrypt(ciphertext, key, additionalData []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: twofish-256 requires 32-byte key, got %d", crypto.ErrInvalidKey, len(key))
	}

	block, err := twofish.NewCipher(key)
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
func (e *TwoFishEncryptor) Algorithm() crypto.EncryptionAlgorithm {
	return crypto.TwoFish
}
