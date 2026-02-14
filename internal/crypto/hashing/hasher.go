package hashing
// Package hashing provides implementations of supported hash algorithms:
// SHA-2 (256/384/512), Keccak (256/512), and Argon2id.
package hashing

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"

	"golang.org/x/crypto/sha3"

	"github.com/leviackerman/maltose/internal/crypto"
	"golang.org/x/crypto/argon2"
)

// Ensure interfaces are satisfied.
var (
	_ crypto.Hasher = (*SHA256Hasher)(nil)
	_ crypto.Hasher = (*SHA384Hasher)(nil)
	_ crypto.Hasher = (*SHA512Hasher)(nil)
	_ crypto.Hasher = (*Keccak256Hasher)(nil)
	_ crypto.Hasher = (*Keccak512Hasher)(nil)
	_ crypto.Hasher = (*Argon2idHasher)(nil)
)

// ============================================================================
// SHA-256
// ============================================================================

// SHA256Hasher implements crypto.Hasher for SHA-256.
type SHA256Hasher struct{}

func NewSHA256() *SHA256Hasher { return &SHA256Hasher{} }

func (h *SHA256Hasher) Hash(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty input", crypto.ErrHashFailed)
	}
	sum := sha256.Sum256(data)
	return sum[:], nil
}

func (h *SHA256Hasher) HashWithSalt(data, salt []byte) ([]byte, error) {
	if len(salt) == 0 {
		return h.Hash(data)
	}
	input := append(salt, data...)
	sum := sha256.Sum256(input)
	return sum[:], nil
}

func (h *SHA256Hasher) Algorithm() crypto.HashAlgorithm { return crypto.SHA256 }

// ============================================================================
// SHA-384
// ============================================================================

// SHA384Hasher implements crypto.Hasher for SHA-384.
type SHA384Hasher struct{}

func NewSHA384() *SHA384Hasher { return &SHA384Hasher{} }

func (h *SHA384Hasher) Hash(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty input", crypto.ErrHashFailed)
	}
	sum := sha512.Sum384(data)
	return sum[:], nil
}

func (h *SHA384Hasher) HashWithSalt(data, salt []byte) ([]byte, error) {
	if len(salt) == 0 {
		return h.Hash(data)
	}
	input := append(salt, data...)
	sum := sha512.Sum384(input)
	return sum[:], nil
}

func (h *SHA384Hasher) Algorithm() crypto.HashAlgorithm { return crypto.SHA384 }

// ============================================================================
// SHA-512
// ============================================================================

// SHA512Hasher implements crypto.Hasher for SHA-512.
type SHA512Hasher struct{}

func NewSHA512() *SHA512Hasher { return &SHA512Hasher{} }

func (h *SHA512Hasher) Hash(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty input", crypto.ErrHashFailed)
	}
	sum := sha512.Sum512(data)
	return sum[:], nil
}

func (h *SHA512Hasher) HashWithSalt(data, salt []byte) ([]byte, error) {
	if len(salt) == 0 {
		return h.Hash(data)
	}
	input := append(salt, data...)
	sum := sha512.Sum512(input)
	return sum[:], nil
}

func (h *SHA512Hasher) Algorithm() crypto.HashAlgorithm { return crypto.SHA512 }

// ============================================================================
// Keccak-256
// ============================================================================

// Keccak256Hasher implements crypto.Hasher for Keccak-256.
type Keccak256Hasher struct{}

func NewKeccak256() *Keccak256Hasher { return &Keccak256Hasher{} }

func (h *Keccak256Hasher) Hash(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty input", crypto.ErrHashFailed)
	}
	sum := sha3.NewLegacyKeccak256()
	sum.Write(data)
	return sum.Sum(nil), nil
}

func (h *Keccak256Hasher) HashWithSalt(data, salt []byte) ([]byte, error) {
	if len(salt) == 0 {
		return h.Hash(data)
	}
	input := append(salt, data...)
	sum := sha3.NewLegacyKeccak256()
	sum.Write(input)
	return sum.Sum(nil), nil
}

func (h *Keccak256Hasher) Algorithm() crypto.HashAlgorithm { return crypto.Keccak256 }

// ============================================================================
// Keccak-512
// ============================================================================

// Keccak512Hasher implements crypto.Hasher for Keccak-512.
type Keccak512Hasher struct{}

func NewKeccak512() *Keccak512Hasher { return &Keccak512Hasher{} }

func (h *Keccak512Hasher) Hash(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty input", crypto.ErrHashFailed)
	}
	sum := sha3.NewLegacyKeccak512()
	sum.Write(data)
	return sum.Sum(nil), nil
}

func (h *Keccak512Hasher) HashWithSalt(data, salt []byte) ([]byte, error) {
	if len(salt) == 0 {
		return h.Hash(data)
	}
	input := append(salt, data...)
	sum := sha3.NewLegacyKeccak512()
	sum.Write(input)
	return sum.Sum(nil), nil
}

func (h *Keccak512Hasher) Algorithm() crypto.HashAlgorithm { return crypto.Keccak512 }

// ============================================================================
// Argon2id
// ============================================================================

// Argon2idParams configures the Argon2id algorithm.
type Argon2idParams struct {
	Time    uint32 // Number of passes
	Memory  uint32 // Memory size in KiB
	Threads uint8  // Number of threads
	KeyLen  uint32 // Desired key length
}

// DefaultArgon2idParams returns sensible defaults for Argon2id.
func DefaultArgon2idParams() Argon2idParams {
	return Argon2idParams{
		Time:    3,
		Memory:  64 * 1024, // 64 MB
		Threads: 4,
		KeyLen:  32,
	}
}

// Argon2idHasher implements crypto.Hasher for Argon2id.
type Argon2idHasher struct {
	params Argon2idParams
}

// NewArgon2id creates a new Argon2id hasher with the given params.
// If params is zero-valued, defaults are used.
func NewArgon2id(params Argon2idParams) *Argon2idHasher {
	if params == (Argon2idParams{}) {
		params = DefaultArgon2idParams()
	}
	return &Argon2idHasher{params: params}
}

func (h *Argon2idHasher) Hash(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty input", crypto.ErrHashFailed)
	}
	// Argon2id requires a salt; use a portion of the data itself as salt
	// when none is explicitly provided (callers should use HashWithSalt).
	salt := make([]byte, 16)
	copy(salt, data[:min(len(data), 16)])
	return h.HashWithSalt(data, salt)
}

func (h *Argon2idHasher) HashWithSalt(data, salt []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty input", crypto.ErrHashFailed)
	}
	if len(salt) == 0 {
		return nil, errors.New("argon2id: salt must not be empty")
	}
	hash := argon2.IDKey(data, salt, h.params.Time, h.params.Memory, h.params.Threads, h.params.KeyLen)
	return hash, nil
}

func (h *Argon2idHasher) Algorithm() crypto.HashAlgorithm { return crypto.Argon2id }

// ============================================================================
// Factory
// ============================================================================

// NewHasher creates a Hasher for the given algorithm.
func NewHasher(alg crypto.HashAlgorithm) (crypto.Hasher, error) {
	switch alg {
	case crypto.SHA256:
		return NewSHA256(), nil
	case crypto.SHA384:
		return NewSHA384(), nil
	case crypto.SHA512:
		return NewSHA512(), nil
	case crypto.Keccak256:
		return NewKeccak256(), nil
	case crypto.Keccak512:
		return NewKeccak512(), nil
	case crypto.Argon2id:
		return NewArgon2id(DefaultArgon2idParams()), nil
	default:
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
}

// HexHash is a convenience wrapper that returns the hex-encoded hash.
func HexHash(h crypto.Hasher, data []byte) (string, error) {
	b, err := h.Hash(data)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
