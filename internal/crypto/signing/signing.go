package signing

import (
	"fmt"

	"github.com/leviackerman/maltose/internal/crypto"
)

// NewSigner creates a Signer for the given algorithm.
func NewSigner(alg crypto.SigningAlgorithm) (crypto.Signer, error) {
	switch alg {
	case crypto.PGP:
		return NewPGP(), nil
	case crypto.ECCr1:
		return NewECCr1(), nil
	case crypto.ECCk1:
		return NewECCk1(), nil
	case crypto.Ed25519:
		return NewEd25519(), nil
	case crypto.BLS:
		return NewBLS(), nil
	default:
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
}

// GenerateKey generates a key pair for the given signing algorithm.
func GenerateKey(alg crypto.SigningAlgorithm) (*crypto.KeyPair, error) {
	switch alg {
	case crypto.ECCr1:
		return GenerateECCr1Key()
	case crypto.ECCk1:
		return GenerateECCk1Key()
	case crypto.Ed25519:
		return GenerateEd25519Key()
	case crypto.BLS:
		return GenerateBLSKey()
	case crypto.PGP:
		return GeneratePGPKey()
	default:
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
}
