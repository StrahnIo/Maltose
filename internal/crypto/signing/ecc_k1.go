package signing

import (
	"crypto/sha256"
	"fmt"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
	"github.com/leviackerman/maltose/internal/crypto"
)

// Ensure interface compliance.
var _ crypto.Signer = (*ECCk1Signer)(nil)

// ECCk1Signer implements crypto.Signer for ECDSA on secp256k1.
type ECCk1Signer struct{}

// NewECCk1 creates a new ECDSA secp256k1 signer.
func NewECCk1() *ECCk1Signer {
	return &ECCk1Signer{}
}

// Sign signs data using ECDSA on secp256k1.
// The private key must be a raw 32-byte secret scalar.
func (s *ECCk1Signer) Sign(data []byte, privateKey *crypto.KeyPair) ([]byte, error) {
	if privateKey == nil || len(privateKey.PrivateKey) == 0 {
		return nil, fmt.Errorf("%w: no private key provided", crypto.ErrSigningFailed)
	}

	priv := secp256k1.PrivKeyFromBytes(privateKey.PrivateKey)
	hashed := sha256.Sum256(data)
	sig := ecdsa.Sign(priv, hashed[:])

	return sig.Serialize(), nil
}

// Verify verifies an ECDSA secp256k1 signature.
// The public key must be a compressed 33-byte secp256k1 public key.
// Expects a DER-encoded signature.
func (s *ECCk1Signer) Verify(data, signature []byte, publicKey *crypto.KeyPair) (bool, error) {
	if publicKey == nil || len(publicKey.PublicKey) == 0 {
		return false, fmt.Errorf("%w: no public key provided", crypto.ErrVerificationFailed)
	}

	pub, err := secp256k1.ParsePubKey(publicKey.PublicKey)
	if err != nil {
		return false, fmt.Errorf("%w: failed to parse secp256k1 public key: %v", crypto.ErrInvalidKey, err)
	}

	sig, err := ecdsa.ParseDERSignature(signature)
	if err != nil {
		return false, fmt.Errorf("%w: failed to parse DER signature: %v", crypto.ErrInvalidSignature, err)
	}

	hashed := sha256.Sum256(data)
	return sig.Verify(hashed[:], pub), nil
}

// Algorithm returns the signing algorithm identifier.
func (s *ECCk1Signer) Algorithm() crypto.SigningAlgorithm {
	return crypto.ECCk1
}

// GenerateECCk1Key generates a new secp256k1 key pair.
// Returns a key pair with a 32-byte private key and 33-byte compressed public key.
func GenerateECCk1Key() (*crypto.KeyPair, error) {
	priv, err := secp256k1.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	privBytes := priv.Serialize()
	pubBytes := priv.PubKey().SerializeCompressed()

	return &crypto.KeyPair{
		Type:       crypto.KeyTypeECCk1,
		PublicKey:  pubBytes,
		PrivateKey: privBytes,
	}, nil
}
