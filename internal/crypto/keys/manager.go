package keys
package keys

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"sync"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/leviackerman/maltose/internal/crypto"
)

// Ensure interface compliance.
var _ crypto.KeyManager = (*Manager)(nil)

// Manager implements crypto.KeyManager with in-memory storage.
type Manager struct {
	mu   sync.RWMutex
	keys map[string]*crypto.KeyPair
}

// NewManager creates a new in-memory key manager.
func NewManager() *Manager {
	return &Manager{
		keys: make(map[string]*crypto.KeyPair),
	}
}

// Generate generates a new key pair of the given type.
func (m *Manager) Generate(kt crypto.KeyType, opts ...crypto.KeyOption) (*crypto.KeyPair, error) {
	opt := &crypto.KeyOptions{}
	for _, o := range opts {
		o(opt)
	}

	var kp *crypto.KeyPair
	var err error

	switch kt {
	case crypto.KeyTypeRSA:
		kp, err = generateRSA(opt.Bits)
	case crypto.KeyTypeECCr1:
		kp, err = generateECDSA(elliptic.P256(), crypto.KeyTypeECCr1)
	case crypto.KeyTypeECCk1:
		kp, err = generateSecp256k1()
	case crypto.KeyTypeEd25519:
		kp, err = generateEd25519()
	case crypto.KeyTypeBLS:
		return nil, fmt.Errorf("%w: BLS key generation not supported in key manager; use signing.GenerateBLSKey", crypto.ErrNotSupported)
	case crypto.KeyTypeSymmetric:
		kp, err = generateSymmetric(opt.Bits)
	default:
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, kt)
	}

	if err != nil {
		return nil, err
	}

	kp.Label = opt.Label
	kp.ID = fmt.Sprintf("%s-%s", kt.String(), generateID())

	m.mu.Lock()
	m.keys[kp.ID] = kp
	m.mu.Unlock()

	return kp, nil
}

// Import imports an existing key pair.
func (m *Manager) Import(kp *crypto.KeyPair) error {
	if kp == nil {
		return fmt.Errorf("%w: nil key pair", crypto.ErrInvalidKey)
	}
	if len(kp.PublicKey) == 0 && len(kp.PrivateKey) == 0 {
		return fmt.Errorf("%w: key pair has no key material", crypto.ErrInvalidKey)
	}
	if kp.ID == "" {
		kp.ID = fmt.Sprintf("%s-%s", kp.Type.String(), generateID())
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.keys[kp.ID]; exists {
		return fmt.Errorf("%w: key with ID %s already exists", crypto.ErrInvalidKey, kp.ID)
	}

	// Copy to prevent external mutation.
	clone := &crypto.KeyPair{
		Type:       kp.Type,
		PublicKey:  append([]byte{}, kp.PublicKey...),
		PrivateKey: append([]byte{}, kp.PrivateKey...),
		Label:      kp.Label,
		ID:         kp.ID,
	}
	m.keys[clone.ID] = clone
	return nil
}

// Export exports a key pair by ID.
func (m *Manager) Export(id string) (*crypto.KeyPair, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	kp, ok := m.keys[id]
	if !ok {
		return nil, fmt.Errorf("%w: key %s not found", crypto.ErrKeyNotFound, id)
	}

	// Return a copy to prevent external mutation.
	return &crypto.KeyPair{
		Type:       kp.Type,
		PublicKey:  append([]byte{}, kp.PublicKey...),
		PrivateKey: append([]byte{}, kp.PrivateKey...),
		Label:      kp.Label,
		ID:         kp.ID,
	}, nil
}

// Delete removes a key pair by ID.
func (m *Manager) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.keys[id]; !ok {
		return fmt.Errorf("%w: key %s not found", crypto.ErrKeyNotFound, id)
	}

	delete(m.keys, id)
	return nil
}

// List returns all stored key IDs with their types.
func (m *Manager) List() ([]crypto.KeyEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	entries := make([]crypto.KeyEntry, 0, len(m.keys))
	for _, kp := range m.keys {
		entries = append(entries, crypto.KeyEntry{
			ID:    kp.ID,
			Type:  kp.Type,
			Label: kp.Label,
		})
	}
	return entries, nil
}

// ============================================================================
// Internal key generation helpers
// ============================================================================

func generateRSA(bits int) (*crypto.KeyPair, error) {
	if bits == 0 {
		bits = 2048
	}
	if bits < 2048 {
		return nil, fmt.Errorf("%w: RSA key size must be at least 2048 bits", crypto.ErrKeyGenerationFailed)
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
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

func generateECDSA(curve elliptic.Curve, kt crypto.KeyType) (*crypto.KeyPair, error) {
	privateKey, err := ecdsa.GenerateKey(curve, rand.Reader)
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
		Type:       kt,
		PublicKey:  pubDER,
		PrivateKey: privDER,
	}, nil
}

func generateSecp256k1() (*crypto.KeyPair, error) {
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

func generateEd25519() (*crypto.KeyPair, error) {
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

func generateSymmetric(bits int) (*crypto.KeyPair, error) {
	if bits == 0 {
		bits = 256
	}
	if bits%8 != 0 {
		return nil, fmt.Errorf("%w: symmetric key size must be a multiple of 8", crypto.ErrKeyGenerationFailed)
	}

	key := make([]byte, bits/8)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("%w: %v", crypto.ErrKeyGenerationFailed, err)
	}

	return &crypto.KeyPair{
		Type:       crypto.KeyTypeSymmetric,
		PrivateKey: key,
	}, nil
}

func generateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}
