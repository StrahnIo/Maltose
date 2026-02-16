package signing
package signing

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"fmt"

	"github.com/leviackerman/maltose/internal/crypto"
)

// Ensure interface compliance.
var _ crypto.Signer = (*PGPSigner)(nil)

// PGPSigner implements crypto.Signer for RSA-based PGP-style signing.
type PGPSigner struct{}

// NewPGP creates a new PGP signer.
func NewPGP() *PGPSigner {
	return &PGPSigner{}
}

// Sign signs data using RSA-PSS with SHA-256.
// The private key in keyPair must be a DER-encoded RSA private key.
func (s *PGPSigner) Sign(data []byte, privateKey *crypto.KeyPair) ([]byte, error) {
	if privateKey == nil || len(privateKey.PrivateKey) == 0 {
		return nil, fmt.Errorf("%w: no private key provided", crypto.ErrSigningFailed)
	}

	key, err := x509.ParsePKCS8PrivateKey(privateKey.PrivateKey)
	if err != nil {
		// Try PKCS1 as fallback.
		key, err = x509.ParsePKCS1PrivateKey(privateKey.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to parse PGP private key: %v", crypto.ErrInvalidKey, err)
		}
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%w: PGP signer requires an RSA private key", crypto.ErrInvalidKey)
	}

	hashed := sha256.Sum256(data)
	signature, err := rsa.SignPSS(rand.Reader, rsaKey, crypto.SHA256, hashed[:], nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrSigningFailed, err)
	}

	return signature, nil
}

// Verify verifies an RSA-PSS signature.
// The public key in keyPair must be a DER-encoded RSA public key.
func (s *PGPSigner) Verify(data, signature []byte, publicKey *crypto.KeyPair) (bool, error) {
	if publicKey == nil || len(publicKey.PublicKey) == 0 {
		return false, fmt.Errorf("%w: no public key provided", crypto.ErrVerificationFailed)
	}

	key, err := x509.ParsePKIXPublicKey(publicKey.PublicKey)
	if err != nil {
		return false, fmt.Errorf("%w: failed to parse PGP public key: %v", crypto.ErrInvalidKey, err)
	}

	rsaKey, ok := key.(*rsa.PublicKey)
	if !ok {
		return false, fmt.Errorf("%w: PGP verifier requires an RSA public key", crypto.ErrInvalidKey)
	}

	hashed := sha256.Sum256(data)
	if err := rsa.VerifyPSS(rsaKey, crypto.SHA256, hashed[:], signature, nil); err != nil {
		return false, nil
	}

	return true, nil
}

// Algorithm returns the signing algorithm identifier.
func (s *PGPSigner) Algorithm() crypto.SigningAlgorithm {
	return crypto.PGP
}

// GeneratePGPKey generates a new RSA key pair for PGP-style signing.
func GeneratePGPKey() (*crypto.KeyPair, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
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
		Type:       crypto.KeyTypeRSA,
		PublicKey:  pubDER,
		PrivateKey: privDER,
	}, nil
}
