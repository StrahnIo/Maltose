package signing

import (
	"crypto/rand"
	"fmt"
	"io"

	"github.com/leviackerman/maltose/internal/crypto"
)

// Ensure interface compliance.
var _ crypto.Signer = (*BLSSigner)(nil)

// BLSSigner implements crypto.Signer for BLS12-381.
type BLSSigner struct{}

// NewBLS creates a new BLS12-381 signer.
func NewBLS() *BLSSigner {
	return &BLSSigner{}
}

// blsCurve holds a shared BLS12-381 curve instance.
var blsCurve = bls12381.NewEngine()

// Sign signs data using BLS12-381.
// The private key must be a raw 32-byte secret scalar (big-endian).
func (s *BLSSigner) Sign(data []byte, privateKey *crypto.KeyPair) ([]byte, error) {
	if privateKey == nil || len(privateKey.PrivateKey) == 0 {
		return nil, fmt.Errorf("%w: no private key provided", crypto.ErrSigningFailed)
	}

	if len(privateKey.PrivateKey) != 32 {
		return nil, fmt.Errorf("%w: BLS private key must be 32 bytes", crypto.ErrInvalidKey)
	}

	// Hash the message to a point on G2.
	domain := []byte("BLS_SIG_BLS12381G2_XMD:SHA-256_SSWU_RO_")
	pointG2, err := bls12381.HashToG2(data, domain)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to hash to G2: %v", crypto.ErrSigningFailed, err)
	}

	// Parse the secret key as a scalar.
	var sk bls12381.Fr
	if err := sk.SetBytes(privateKey.PrivateKey); err != nil {
		return nil, fmt.Errorf("%w: invalid BLS secret key: %v", crypto.ErrInvalidKey, err)
	}

	// Sign: signature = sk * H(m) in G2.
	sigG2 := blsCurve.G2.MulScalar(pointG2, &sk)
	sigBytes := sigG2.ToCompressed()

	return sigBytes, nil
}

// Verify verifies a BLS12-381 signature.
// The public key must be a compressed 48-byte G1 point.
// The signature must be a compressed 96-byte G2 point.
func (s *BLSSigner) Verify(data, signature []byte, publicKey *crypto.KeyPair) (bool, error) {
	if publicKey == nil || len(publicKey.PublicKey) == 0 {
		return false, fmt.Errorf("%w: no public key provided", crypto.ErrVerificationFailed)
	}

	if len(publicKey.PublicKey) != 48 {
		return false, fmt.Errorf("%w: BLS public key must be 48 bytes (compressed G1)", crypto.ErrInvalidKey)
	}

	if len(signature) != 96 {
		return false, fmt.Errorf("%w: BLS signature must be 96 bytes (compressed G2)", crypto.ErrInvalidSignature)
	}

	// Parse public key (G1 point).
	pkG1, err := bls12381.NewG1().FromCompressed(publicKey.PublicKey)
	if err != nil {
		return false, fmt.Errorf("%w: invalid BLS public key: %v", crypto.ErrInvalidKey, err)
	}

	// Parse signature (G2 point).
	sigG2, err := bls12381.NewG2().FromCompressed(signature)
	if err != nil {
		return false, fmt.Errorf("%w: invalid BLS signature: %v", crypto.ErrInvalidSignature, err)
	}

	// Hash the message to a point on G2.
	domain := []byte("BLS_SIG_BLS12381G2_XMD:SHA-256_SSWU_RO_")
	msgG2, err := bls12381.HashToG2(data, domain)
	if err != nil {
		return false, fmt.Errorf("%w: failed to hash to G2: %v", crypto.ErrVerificationFailed, err)
	}

	// Verify: e(pk, H(m)) == e(g1, sig)
	// Using the optimal Ate pairing.
	engine := bls12381.NewEngine()
	engine.AddPair(pkG1, msgG2)
	engine.AddPairInv(bls12381.NewG1().One(), sigG2)
	return engine.Check(), nil
}

// Algorithm returns the signing algorithm identifier.
func (s *BLSSigner) Algorithm() crypto.SigningAlgorithm {
	return crypto.BLS
}

// GenerateBLSKey generates a new BLS12-381 key pair.
// Returns a key pair with a 32-byte secret key and 48-byte compressed G1 public key.
func GenerateBLSKey() (*crypto.KeyPair, error) {
	// Generate random 32-byte secret key.
	sk := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, sk); err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	// Compute public key: pk = sk * g1.
	var fr bls12381.Fr
	if err := fr.SetBytes(sk); err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	g1 := bls12381.NewG1()
	pkG1 := g1.MulScalar(g1.One(), &fr)
	pkBytes := pkG1.ToCompressed()

	return &crypto.KeyPair{
		Type:       crypto.KeyTypeBLS,
		PublicKey:  pkBytes,
		PrivateKey: sk,
	}, nil
}
