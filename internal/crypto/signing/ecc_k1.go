package signing

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"fmt"
	"math/big"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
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
// The private key must be a DER-encoded PKCS8 ECDSA private key.
func (s *ECCk1Signer) Sign(data []byte, privateKey *crypto.KeyPair) ([]byte, error) {
	if privateKey == nil || len(privateKey.PrivateKey) == 0 {
		return nil, fmt.Errorf("%w: no private key provided", crypto.ErrSigningFailed)
	}

	key, err := x509.ParsePKCS8PrivateKey(privateKey.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to parse ECC k1 private key: %v", crypto.ErrInvalidKey, err)
	}

	ecKey, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%w: ECC k1 signer requires an ECDSA private key", crypto.ErrInvalidKey)
	}

	hashed := sha256.Sum256(data)
	r, sSig, err := ecdsa.Sign(rand.Reader, ecKey, hashed[:])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrSigningFailed, err)
	}

	// Encode as r||s (64 bytes for secp256k1).
	sig := append(r.Bytes(), sSig.Bytes()...)
	return sig, nil
}

// Verify verifies an ECDSA secp256k1 signature.
// Expects signature in r||s format (64 bytes).
func (s *ECCk1Signer) Verify(data, signature []byte, publicKey *crypto.KeyPair) (bool, error) {
	if publicKey == nil || len(publicKey.PublicKey) == 0 {
		return false, fmt.Errorf("%w: no public key provided", crypto.ErrVerificationFailed)
	}

	key, err := x509.ParsePKIXPublicKey(publicKey.PublicKey)
	if err != nil {
		return false, fmt.Errorf("%w: failed to parse ECC k1 public key: %v", crypto.ErrInvalidKey, err)
	}

	ecKey, ok := key.(*ecdsa.PublicKey)
	if !ok {
		return false, fmt.Errorf("%w: ECC k1 verifier requires an ECDSA public key", crypto.ErrInvalidKey)
	}

	if len(signature) != 64 {
		return false, fmt.Errorf("%w: ECC k1 signature must be 64 bytes", crypto.ErrInvalidSignature)
	}

	r := new(big.Int).SetBytes(signature[:32])
	sSig := new(big.Int).SetBytes(signature[32:])

	hashed := sha256.Sum256(data)
	return ecdsa.Verify(ecKey, hashed[:], r, sSig), nil
}

// Algorithm returns the signing algorithm identifier.
func (s *ECCk1Signer) Algorithm() crypto.SigningAlgorithm {
	return crypto.ECCk1
}

// GenerateECCk1Key generates a new secp256k1 key pair.
func GenerateECCk1Key() (*crypto.KeyPair, error) {
	privateKey, err := ecdsa.GenerateKey(secp256k1.S256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	privDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	return &crypto.KeyPair{
		Type:       crypto.KeyTypeECCk1,
		PublicKey:  pubDER,
		PrivateKey: privDER,
	}, nil
}
