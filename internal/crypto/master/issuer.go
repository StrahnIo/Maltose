package master

import (
	"fmt"
	"sync"

	"github.com/leviackerman/maltose/internal/crypto"
	"github.com/leviackerman/maltose/internal/crypto/encryption"
	"github.com/leviackerman/maltose/internal/crypto/hashing"
	"github.com/leviackerman/maltose/internal/crypto/keys"
	"github.com/leviackerman/maltose/internal/crypto/signing"
)

// MasterIssuer is the central orchestrator for all cryptographic operations.
// It manages clients, keys, and delegates to the appropriate algorithm
// implementations based on client capabilities and feature sets.
type MasterIssuer struct {
	mu         sync.RWMutex
	clients    map[string]*crypto.Client
	keyManager crypto.KeyManager
	hashers    map[crypto.HashAlgorithm]crypto.Hasher
	encryptors map[crypto.EncryptionAlgorithm]crypto.Encryptor
	signers    map[crypto.SigningAlgorithm]crypto.Signer
}

// Option configures the MasterIssuer.
type Option func(*MasterIssuer)

// WithKeyManager sets a custom key manager for the issuer.
func WithKeyManager(km crypto.KeyManager) Option {
	return func(m *MasterIssuer) {
		m.keyManager = km
	}
}

// New creates a new MasterIssuer with all algorithm implementations loaded.
func New(opts ...Option) *MasterIssuer {
	m := &MasterIssuer{
		clients:    make(map[string]*crypto.Client),
		hashers:    make(map[crypto.HashAlgorithm]crypto.Hasher),
		encryptors: make(map[crypto.EncryptionAlgorithm]crypto.Encryptor),
		signers:    make(map[crypto.SigningAlgorithm]crypto.Signer),
	}

	for _, opt := range opts {
		opt(m)
	}

	if m.keyManager == nil {
		m.keyManager = keys.NewManager()
	}

	// Load all hashers.
	hashAlgs := []crypto.HashAlgorithm{
		crypto.SHA256, crypto.SHA384, crypto.SHA512,
		crypto.Keccak256, crypto.Keccak512, crypto.Argon2id,
	}
	for _, alg := range hashAlgs {
		if h, err := hashing.NewHasher(alg); err == nil {
			m.hashers[alg] = h
		}
	}

	// Load all encryptors.
	encAlgs := []crypto.EncryptionAlgorithm{
		crypto.AES256GCM, crypto.ChaCha20Poly1305, crypto.TwoFish,
	}
	for _, alg := range encAlgs {
		if e, err := encryption.NewEncryptor(alg); err == nil {
			m.encryptors[alg] = e
		}
	}

	// Load all signers.
	sigAlgs := []crypto.SigningAlgorithm{
		crypto.PGP, crypto.ECCr1, crypto.ECCk1, crypto.Ed25519, crypto.BLS,
	}
	for _, alg := range sigAlgs {
		if s, err := signing.NewSigner(alg); err == nil {
			m.signers[alg] = s
		}
	}

	return m
}

// ============================================================================
// Client Management
// ============================================================================

// RegisterClient adds a client to the issuer.
func (m *MasterIssuer) RegisterClient(client *crypto.Client) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if client == nil {
		return fmt.Errorf("cannot register nil client")
	}
	if client.ID == "" {
		return fmt.Errorf("client must have an ID")
	}
	if _, exists := m.clients[client.ID]; exists {
		return fmt.Errorf("client %s already registered", client.ID)
	}

	m.clients[client.ID] = client
	return nil
}

// UnregisterClient removes a client from the issuer.
func (m *MasterIssuer) UnregisterClient(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.clients[id]; !exists {
		return fmt.Errorf("client %s not found", id)
	}

	delete(m.clients, id)
	return nil
}

// GetClient returns a registered client by ID.
func (m *MasterIssuer) GetClient(id string) (*crypto.Client, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	client, exists := m.clients[id]
	if !exists {
		return nil, fmt.Errorf("client %s not found", id)
	}
	return client, nil
}

// ListClients returns all registered client IDs.
func (m *MasterIssuer) ListClients() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	ids := make([]string, 0, len(m.clients))
	for id := range m.clients {
		ids = append(ids, id)
	}
	return ids
}

// ClientCount returns the number of registered clients.
func (m *MasterIssuer) ClientCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.clients)
}

// ============================================================================
// Key Management
// ============================================================================

// KeyManager returns the underlying key manager.
func (m *MasterIssuer) KeyManager() crypto.KeyManager {
	return m.keyManager
}

// GenerateKey generates a key for a client and associates it.
func (m *MasterIssuer) GenerateKey(clientID string, kt crypto.KeyType, opts ...crypto.KeyOption) (*crypto.KeyPair, error) {
	client, err := m.GetClient(clientID)
	if err != nil {
		return nil, err
	}

	kp, err := m.keyManager.Generate(kt, opts...)
	if err != nil {
		return nil, err
	}

	client.Keys = append(client.Keys, kp)
	return kp, nil
}

// AssignKey assigns an existing key to a client.
func (m *MasterIssuer) AssignKey(clientID, keyID string) error {
	client, err := m.GetClient(clientID)
	if err != nil {
		return err
	}

	kp, err := m.keyManager.Export(keyID)
	if err != nil {
		return err
	}

	client.Keys = append(client.Keys, kp)
	return nil
}

// ============================================================================
// Hashing Operations
// ============================================================================

// Hash computes a hash using the specified algorithm.
func (m *MasterIssuer) Hash(alg crypto.HashAlgorithm, data []byte) ([]byte, error) {
	h, ok := m.hashers[alg]
	if !ok {
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
	return h.Hash(data)
}

// HashWithSalt computes a salted hash using the specified algorithm.
func (m *MasterIssuer) HashWithSalt(alg crypto.HashAlgorithm, data, salt []byte) ([]byte, error) {
	h, ok := m.hashers[alg]
	if !ok {
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
	return h.HashWithSalt(data, salt)
}

// Hasher returns the Hasher for the given algorithm.
func (m *MasterIssuer) Hasher(alg crypto.HashAlgorithm) (crypto.Hasher, error) {
	h, ok := m.hashers[alg]
	if !ok {
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
	return h, nil
}

// RecommendedHash returns the best hash algorithm for a client's capabilities.
func (m *MasterIssuer) RecommendedHash(clientID string) (crypto.HashAlgorithm, error) {
	client, err := m.GetClient(clientID)
	if err != nil {
		return crypto.HashUnknown, err
	}

	fs := client.FeatureSet
	if fs.Hardware.Has(crypto.CapSHAExtensions) || fs.Hardware.Has(crypto.CapARMCE) {
		return crypto.SHA256, nil
	}
	return crypto.SHA256, nil
}

// ============================================================================
// Encryption Operations
// ============================================================================

// Encrypt encrypts data using the specified algorithm.
func (m *MasterIssuer) Encrypt(alg crypto.EncryptionAlgorithm, plaintext, key, additionalData []byte) ([]byte, error) {
	e, ok := m.encryptors[alg]
	if !ok {
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
	return e.Encrypt(plaintext, key, additionalData)
}

// Decrypt decrypts data using the specified algorithm.
func (m *MasterIssuer) Decrypt(alg crypto.EncryptionAlgorithm, ciphertext, key, additionalData []byte) ([]byte, error) {
	e, ok := m.encryptors[alg]
	if !ok {
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
	return e.Decrypt(ciphertext, key, additionalData)
}

// Encryptor returns the Encryptor for the given algorithm.
func (m *MasterIssuer) Encryptor(alg crypto.EncryptionAlgorithm) (crypto.Encryptor, error) {
	e, ok := m.encryptors[alg]
	if !ok {
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
	return e, nil
}

// RecommendedEncryption returns the best encryption algorithm for a client's capabilities.
func (m *MasterIssuer) RecommendedEncryption(clientID string) (crypto.EncryptionAlgorithm, error) {
	client, err := m.GetClient(clientID)
	if err != nil {
		return crypto.EncUnknown, err
	}

	fs := client.FeatureSet
	if fs.Hardware.Has(crypto.CapAESNI) || fs.Hardware.Has(crypto.CapARMCE) {
		return crypto.AES256GCM, nil
	}
	return crypto.ChaCha20Poly1305, nil
}

// ============================================================================
// Signing Operations
// ============================================================================

// Sign signs data using the specified algorithm and client's key.
func (m *MasterIssuer) Sign(alg crypto.SigningAlgorithm, data []byte, clientID string) ([]byte, error) {
	client, err := m.GetClient(clientID)
	if err != nil {
		return nil, err
	}

	s, ok := m.signers[alg]
	if !ok {
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}

	// Find the first key matching the algorithm's key type.
	keyType := algorithmToKeyType(alg)
	var kp *crypto.KeyPair
	for _, k := range client.Keys {
		if k.Type == keyType {
			kp = k
			break
		}
	}
	if kp == nil {
		return nil, fmt.Errorf("%w: no %s key found for client %s", crypto.ErrKeyNotFound, keyType, clientID)
	}

	return s.Sign(data, kp)
}

// Verify verifies a signature using the specified algorithm and client's key.
func (m *MasterIssuer) Verify(alg crypto.SigningAlgorithm, data, signature []byte, clientID string) (bool, error) {
	client, err := m.GetClient(clientID)
	if err != nil {
		return false, err
	}

	s, ok := m.signers[alg]
	if !ok {
		return false, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}

	keyType := algorithmToKeyType(alg)
	var kp *crypto.KeyPair
	for _, k := range client.Keys {
		if k.Type == keyType {
			kp = k
			break
		}
	}
	if kp == nil {
		return false, fmt.Errorf("%w: no %s key found for client %s", crypto.ErrKeyNotFound, keyType, clientID)
	}

	return s.Verify(data, signature, kp)
}

// Signer returns the Signer for the given algorithm.
func (m *MasterIssuer) Signer(alg crypto.SigningAlgorithm) (crypto.Signer, error) {
	s, ok := m.signers[alg]
	if !ok {
		return nil, fmt.Errorf("%w: %s", crypto.ErrUnsupportedAlgorithm, alg)
	}
	return s, nil
}

// RecommendedSigning returns the best signing algorithm for a client's capabilities.
func (m *MasterIssuer) RecommendedSigning(clientID string) (crypto.SigningAlgorithm, error) {
	client, err := m.GetClient(clientID)
	if err != nil {
		return crypto.SignUnknown, err
	}

	fs := client.FeatureSet
	_ = fs // Future: check for hardware TPM, HSM, etc.

	// Ed25519 is fast and secure for most use cases.
	return crypto.Ed25519, nil
}

// ============================================================================
// Utility
// ============================================================================

// algorithmToKeyType maps a signing algorithm to its required key type.
func algorithmToKeyType(alg crypto.SigningAlgorithm) crypto.KeyType {
	switch alg {
	case crypto.PGP:
		return crypto.KeyTypeRSA
	case crypto.ECCr1:
		return crypto.KeyTypeECCr1
	case crypto.ECCk1:
		return crypto.KeyTypeECCk1
	case crypto.Ed25519:
		return crypto.KeyTypeEd25519
	case crypto.BLS:
		return crypto.KeyTypeBLS
	default:
		return crypto.KeyTypeUnknown
	}
}

// AvailableAlgorithms returns all loaded algorithm implementations.
func (m *MasterIssuer) AvailableAlgorithms() struct {
	Hash       []crypto.HashAlgorithm
	Encryption []crypto.EncryptionAlgorithm
	Signing    []crypto.SigningAlgorithm
} {
	var result struct {
		Hash       []crypto.HashAlgorithm
		Encryption []crypto.EncryptionAlgorithm
		Signing    []crypto.SigningAlgorithm
	}

	for alg := range m.hashers {
		result.Hash = append(result.Hash, alg)
	}
	for alg := range m.encryptors {
		result.Encryption = append(result.Encryption, alg)
	}
	for alg := range m.signers {
		result.Signing = append(result.Signing, alg)
	}

	return result
}
