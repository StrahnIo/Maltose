package encryption

import (
	"fmt"

	"github.com/leviackerman/maltose/internal/crypto"
)

// NewEncryptor creates an Encryptor for the given algorithm.
func NewEncryptor(alg crypto.EncryptionAlgorithm) (crypto.Encryptor, error) {
	switch alg {
	case crypto.AES256GCM:
		return NewAES256GCM(), nil
	case crypto.ChaCha20Poly1305:
		return NewChaCha20(), nil
	case crypto.TwoFish:
		return NewTwoFish(), nil
	default:
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
}
