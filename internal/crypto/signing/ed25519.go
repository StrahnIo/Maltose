package signing

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"fmt"

	"github.com/leviackerman/maltose/internal/crypto"
)

// Ensure interface compliance.
var _ crypto.Signer = (*Ed25519Signer)(nil)

// Ed25519Signer implements crypto.Signer for Ed25519.
type Ed25519Signer struct{}

// NewEd25519 creates a new Ed25519 signer.
func NewEd25519() *Ed25519Signer {
	return &Ed25519Signer{}
}

// Sign signs data using Ed25519.
// The private key must be a DER-encoded PKCS8 Ed25519 private key (64 bytes).
func (s *Ed25519Signer) Sign(data []byte, privateKey *crypto.KeyPair) ([]byte, error) {
	if privateKey == nil || len(privateKey.PrivateKey) == 0 {
		return nil, fmt.Errorf("%w: no private key provided", crypto.ErrSigningFailed)
	}

	key, err := x509.ParsePKCS8PrivateKey(privateKey.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to parse Ed25519 private key: %v", crypto.ErrInvalidKey, err)
	}

	edKey, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%w: Ed25519 signer requires an Ed25519 private key", crypto.ErrInvalidKey)
	}

	signature := ed25519.Sign(edKey, data)
	return signature, nil
}

// Verify verifies an Ed25519 signature.
func (s *Ed25519Signer) Verify(data, signature []byte, publicKey *crypto.KeyPair) (bool, error) {
	if publicKey == nil || len(publicKey.PublicKey) == 0 {
		return false, fmt.Errorf("%w: no public key provided", crypto.ErrVerificationFailed)
	}

	key, err := x509.ParsePKIXPublicKey(publicKey.PublicKey)
	if err != nil {
		return false, fmt.Errorf("%w: failed to parse Ed25519 public key: %v", crypto.ErrInvalidKey, err)
	}

	edKey, ok := key.(ed25519.PublicKey)
	if !ok {
		return false, fmt.Errorf("%w: Ed25519 verifier requires an Ed25519 public key", crypto.ErrInvalidKey)
	}

	return ed25519.Verify(edKey, data, signature), nil
}

// Algorithm returns the signing algorithm identifier.
func (s *Ed25519Signer) Algorithm() crypto.SigningAlgorithm {
	return crypto.Ed25519
}

// GenerateEd25519Key generates a new Ed25519 key pair.
func GenerateEd25519Key() (*crypto.KeyPair, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	return &crypto.KeyPair{
		Type:       crypto.KeyTypeEd25519,
		PublicKey:  pubDER,
		PrivateKey: privDER,
	}, nil
}
