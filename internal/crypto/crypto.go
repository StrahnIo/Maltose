package crypto
// Package crypto provides a unified cryptography module for the Maltose project.
// It defines core types, enums, and interfaces for hashing, encryption, signing,
// and key management, along with a MasterIssuer orchestrator.
package crypto

import (
	"crypto"
	"errors"
	"io"
)

// ============================================================================
// Algorithm Enums
// ============================================================================

// HashAlgorithm identifies a supported hashing algorithm.
type HashAlgorithm int

const (
	HashUnknown HashAlgorithm = iota
	SHA256
	SHA384
	SHA512
	Keccak256
	Keccak512
	Argon2id
)

func (a HashAlgorithm) String() string {
	switch a {
	case SHA256:
		return "SHA-256"
	case SHA384:
		return "SHA-384"
	case SHA512:
		return "SHA-512"
	case Keccak256:
		return "Keccak-256"
	case Keccak512:
		return "Keccak-512"
	case Argon2id:
		return "Argon2id"
	default:
		return "Unknown"
	}
}

// EncryptionAlgorithm identifies a supported encryption algorithm.
type EncryptionAlgorithm int

const (
	EncUnknown   EncryptionAlgorithm = iota
	AES256GCM                         // AES-256-GCM (hardware-accelerated)
	ChaCha20Poly1305                  // ChaCha20-Poly1305
	TwoFish                           // TwoFish-256
)

func (a EncryptionAlgorithm) String() string {
	switch a {
	case AES256GCM:
		return "AES-256-GCM"
	case ChaCha20Poly1305:
		return "ChaCha20-Poly1305"
	case TwoFish:
		return "TwoFish-256"
	default:
		return "Unknown"
	}
}

// SigningAlgorithm identifies a supported signing algorithm.
type SigningAlgorithm int

const (
	SignUnknown SigningAlgorithm = iota
	PGP                            // OpenPGP (RSA)
	ECCr1                          // ECDSA secp256r1 (P-256)
	ECCk1                          // ECDSA secp256k1
	Ed25519                        // EdDSA Ed25519
	BLS                            // BLS12-381
)

func (a SigningAlgorithm) String() string {
	switch a {
	case PGP:
		return "PGP"
	case ECCr1:
		return "ECC-secp256r1"
	case ECCk1:
		return "ECC-secp256k1"
	case Ed25519:
		return "Ed25519"
	case BLS:
		return "BLS12-381"
	default:
		return "Unknown"
	}
}

// ============================================================================
// Capabilities
// ============================================================================

// HardwareCapability describes available hardware features.
type HardwareCapability int

const (
	CapNone            HardwareCapability = 0
	CapAESNI           HardwareCapability = 1 << iota // AES-NI instructions
	CapSHAExtensions                                   // SHA extensions
	CapARMCE                                          // ARM Crypto Extensions
	CapSGX                                            // Intel SGX
	CapTPM                                            // Trusted Platform Module
	CapHSM                                            // Hardware Security Module
)

// Has reports whether the capability set includes the given capability.
func (c HardwareCapability) Has(cap HardwareCapability) bool {
	return c&cap != 0
}

// FeatureSet describes the available features and constraints of a client.
type FeatureSet struct {
	Hardware     HardwareCapability
	MaxKeySize   int
	MaxMemoryMB  int
	Parallelism  int
	Label        string
}

// DefaultFeatureSet returns a feature set with sensible defaults.
func DefaultFeatureSet() FeatureSet {
	return FeatureSet{
		Hardware:    CapAESNI | CapSHAExtensions,
		MaxKeySize:  4096,
		MaxMemoryMB: 64,
		Parallelism: 4,
		Label:       "default",
	}
}

// ============================================================================
// Key Types
// ============================================================================

// KeyType describes the type of a cryptographic key.
type KeyType int

const (
	KeyTypeUnknown   KeyType = iota
	KeyTypeRSA               // RSA key pair
	KeyTypeECCr1             // ECDSA secp256r1
	KeyTypeECCk1             // ECDSA secp256k1
	KeyTypeEd25519           // Ed25519
	KeyTypeBLS               // BLS12-381
	KeyTypeSymmetric         // Symmetric key (AES/ChaCha20/TwoFish)
)

func (k KeyType) String() string {
	switch k {
	case KeyTypeRSA:
		return "RSA"
	case KeyTypeECCr1:
		return "ECC-secp256r1"
	case KeyTypeECCk1:
		return "ECC-secp256k1"
	case KeyTypeEd25519:
		return "Ed25519"
	case KeyTypeBLS:
		return "BLS12-381"
	case KeyTypeSymmetric:
		return "Symmetric"
	default:
		return "Unknown"
	}
}

// KeyPair holds a public/private key pair with metadata.
type KeyPair struct {
	Type      KeyType
	PublicKey []byte
	PrivateKey []byte
	Label     string
	ID        string
}

// KeyManager manages cryptographic keys for the system.
type KeyManager interface {
	// Generate generates a new key pair of the given type.
	Generate(kt KeyType, opts ...KeyOption) (*KeyPair, error)

	// Import imports an existing key pair.
	Import(kp *KeyPair) error

	// Export exports a key pair by ID.
	Export(id string) (*KeyPair, error)

	// Delete removes a key pair by ID.
	Delete(id string) error

	// List returns all stored key IDs with their types.
	List() ([]KeyEntry, error)
}

// KeyEntry is a summary of a stored key.
type KeyEntry struct {
	ID    string
	Type  KeyType
	Label string
}

// KeyOption configures key generation.
type KeyOption func(*KeyOptions)

// KeyOptions holds key generation parameters.
type KeyOptions struct {
	Label    string
	Bits     int
	Password string
}

// WithKeyLabel sets a human-readable label for the key.
func WithKeyLabel(label string) KeyOption {
	return func(o *KeyOptions) { o.Label = label }
}

// WithKeyBits sets the key size in bits.
func WithKeyBits(bits int) KeyOption {
	return func(o *KeyOptions) { o.Bits = bits }
}

// WithKeyPassword sets a password for key encryption.
func WithKeyPassword(password string) KeyOption {
	return func(o *KeyOptions) { o.Password = password }
}

// ============================================================================
// Core Interfaces
// ============================================================================

// Hasher provides hashing operations.
type Hasher interface {
	// Hash computes a hash of the given data.
	Hash(data []byte) ([]byte, error)

	// HashWithSalt computes a salted hash (for algorithms that support it).
	HashWithSalt(data, salt []byte) ([]byte, error)

	// Algorithm returns the hash algorithm.
	Algorithm() HashAlgorithm
}

// Encryptor provides encryption and decryption operations.
type Encryptor interface {
	// Encrypt encrypts plaintext with the given key and optional additional data.
	Encrypt(plaintext, key, additionalData []byte) ([]byte, error)

	// Decrypt decrypts ciphertext with the given key and optional additional data.
	Decrypt(ciphertext, key, additionalData []byte) ([]byte, error)

	// Algorithm returns the encryption algorithm.
	Algorithm() EncryptionAlgorithm
}

// Signer provides signing and verification operations.
type Signer interface {
	// Sign signs the given data with the private key.
	Sign(data []byte, privateKey *KeyPair) ([]byte, error)

	// Verify verifies a signature against the given data and public key.
	Verify(data, signature []byte, publicKey *KeyPair) (bool, error)

	// Algorithm returns the signing algorithm.
	Algorithm() SigningAlgorithm
}

// ============================================================================
// Client
// ============================================================================

// Client represents a client with specific capabilities and key material.
type Client struct {
	ID           string
	FeatureSet   FeatureSet
	Keys         []*KeyPair
	Metadata     map[string]string
}

// NewClient creates a new client with the given ID and feature set.
func NewClient(id string, fs FeatureSet) *Client {
	return &Client{
		ID:         id,
		FeatureSet: fs,
		Keys:       make([]*KeyPair, 0),
		Metadata:   make(map[string]string),
	}
}

// ============================================================================
// Errors
// ============================================================================

var (
	ErrUnsupportedAlgorithm = errors.New("unsupported algorithm")
	ErrInvalidKey           = errors.New("invalid key")
	ErrInvalidSignature     = errors.New("invalid signature")
	ErrKeyNotFound          = errors.New("key not found")
	ErrEncryptionFailed     = errors.New("encryption failed")
	ErrDecryptionFailed     = errors.New("decryption failed")
	ErrHashFailed           = errors.New("hashing failed")
	ErrSigningFailed        = errors.New("signing failed")
	ErrVerificationFailed   = errors.New("verification failed")
	ErrKeyGenerationFailed  = errors.New("key generation failed")
	ErrNotSupported         = errors.New("operation not supported by this algorithm")
)

// Ensure crypto.Hash is used (import reference).
var _ crypto.Hash
var _ io.Reader
