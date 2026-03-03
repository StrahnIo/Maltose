package master

import (
	"bytes"
	"testing"

	"github.com/leviackerman/maltose/internal/crypto"
)

func TestNew(t *testing.T) {
	m := New()
	if m == nil {
		t.Fatal("New returned nil")
	}
}

func TestNew_WithKeyManager(t *testing.T) {
	km := &mockKeyManager{}
	m := New(WithKeyManager(km))
	if m.KeyManager() != km {
		t.Fatal("WithKeyManager option not applied")
	}
}

func TestRegisterClient(t *testing.T) {
	m := New()
	client := crypto.NewClient("test-client", crypto.DefaultFeatureSet())

	err := m.RegisterClient(client)
	if err != nil {
		t.Fatalf("RegisterClient failed: %v", err)
	}

	got, err := m.GetClient("test-client")
	if err != nil {
		t.Fatalf("GetClient failed: %v", err)
	}
	if got.ID != "test-client" {
		t.Fatalf("expected client ID 'test-client', got %q", got.ID)
	}
}

func TestRegisterClient_Duplicate(t *testing.T) {
	m := New()
	client := crypto.NewClient("dup", crypto.DefaultFeatureSet())
	m.RegisterClient(client)

	err := m.RegisterClient(crypto.NewClient("dup", crypto.DefaultFeatureSet()))
	if err == nil {
		t.Fatal("expected error for duplicate client registration, got nil")
	}
}

func TestRegisterClient_Nil(t *testing.T) {
	m := New()
	err := m.RegisterClient(nil)
	if err == nil {
		t.Fatal("expected error for nil client, got nil")
	}
}

func TestRegisterClient_EmptyID(t *testing.T) {
	m := New()
	err := m.RegisterClient(crypto.NewClient("", crypto.DefaultFeatureSet()))
	if err == nil {
		t.Fatal("expected error for empty client ID, got nil")
	}
}

func TestUnregisterClient(t *testing.T) {
	m := New()
	m.RegisterClient(crypto.NewClient("client1", crypto.DefaultFeatureSet()))

	err := m.UnregisterClient("client1")
	if err != nil {
		t.Fatalf("UnregisterClient failed: %v", err)
	}

	_, err = m.GetClient("client1")
	if err == nil {
		t.Fatal("expected error after unregistering client, got nil")
	}
}

func TestUnregisterClient_NotFound(t *testing.T) {
	m := New()
	err := m.UnregisterClient("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent client, got nil")
	}
}

func TestGetClient_NotFound(t *testing.T) {
	m := New()
	_, err := m.GetClient("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent client, got nil")
	}
}

func TestListClients(t *testing.T) {
	m := New()
	m.RegisterClient(crypto.NewClient("a", crypto.DefaultFeatureSet()))
	m.RegisterClient(crypto.NewClient("b", crypto.DefaultFeatureSet()))
	m.RegisterClient(crypto.NewClient("c", crypto.DefaultFeatureSet()))

	ids := m.ListClients()
	if len(ids) != 3 {
		t.Fatalf("expected 3 clients, got %d", len(ids))
	}
}

func TestClientCount(t *testing.T) {
	m := New()
	if m.ClientCount() != 0 {
		t.Fatalf("expected 0 clients, got %d", m.ClientCount())
	}
	m.RegisterClient(crypto.NewClient("x", crypto.DefaultFeatureSet()))
	if m.ClientCount() != 1 {
		t.Fatalf("expected 1 client, got %d", m.ClientCount())
	}
}

func TestHash(t *testing.T) {
	m := New()
	data := []byte("hello, maltose")

	hash, err := m.Hash(crypto.SHA256, data)
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}
	if len(hash) != 32 {
		t.Fatalf("expected 32-byte SHA-256 hash, got %d bytes", len(hash))
	}
}

func TestHash_UnknownAlgorithm(t *testing.T) {
	m := New()
	_, err := m.Hash(crypto.HashAlgorithm(99), []byte("data"))
	if err == nil {
		t.Fatal("expected error for unknown hash algorithm, got nil")
	}
}

func TestHashWithSalt(t *testing.T) {
	m := New()
	data := []byte("hello, maltose")
	salt := []byte("sodium-chloride")

	hash, err := m.HashWithSalt(crypto.SHA256, data, salt)
	if err != nil {
		t.Fatalf("HashWithSalt failed: %v", err)
	}
	if len(hash) != 32 {
		t.Fatalf("expected 32-byte hash, got %d bytes", len(hash))
	}
}

func TestHasher(t *testing.T) {
	m := New()
	h, err := m.Hasher(crypto.SHA256)
	if err != nil {
		t.Fatalf("Hasher failed: %v", err)
	}
	if h.Algorithm() != crypto.SHA256 {
		t.Fatalf("expected SHA256 hasher, got %s", h.Algorithm())
	}
}

func TestEncryptDecrypt(t *testing.T) {
	m := New()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	plaintext := []byte("secret data")

	ciphertext, err := m.Encrypt(crypto.AES256GCM, plaintext, key, nil)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	decrypted, err := m.Decrypt(crypto.AES256GCM, ciphertext, key, nil)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted text mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestEncrypt_UnknownAlgorithm(t *testing.T) {
	m := New()
	_, err := m.Encrypt(crypto.EncryptionAlgorithm(99), []byte("data"), make([]byte, 32), nil)
	if err == nil {
		t.Fatal("expected error for unknown encryption algorithm, got nil")
	}
}

func TestEncryptor(t *testing.T) {
	m := New()
	e, err := m.Encryptor(crypto.AES256GCM)
	if err != nil {
		t.Fatalf("Encryptor failed: %v", err)
	}
	if e.Algorithm() != crypto.AES256GCM {
		t.Fatalf("expected AES256GCM encryptor, got %s", e.Algorithm())
	}
}

func TestSignVerify(t *testing.T) {
	m := New()
	client := crypto.NewClient("signer", crypto.DefaultFeatureSet())
	m.RegisterClient(client)

	kp, err := m.GenerateKey("signer", crypto.KeyTypeEd25519)
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}

	data := []byte("message to sign")
	sig, err := m.Sign(crypto.Ed25519, data, "signer")
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := m.Verify(crypto.Ed25519, data, sig, "signer")
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if !valid {
		t.Fatal("signature should be valid")
	}

	// Verify with wrong data.
	valid, err = m.Verify(crypto.Ed25519, []byte("wrong data"), sig, "signer")
	if err != nil {
		t.Fatalf("Verify (wrong data) failed: %v", err)
	}
	if valid {
		t.Fatal("signature should be invalid for wrong data")
	}

	_ = kp
}

func TestSign_NoKey(t *testing.T) {
	m := New()
	client := crypto.NewClient("nokey", crypto.DefaultFeatureSet())
	m.RegisterClient(client)

	_, err := m.Sign(crypto.Ed25519, []byte("data"), "nokey")
	if err == nil {
		t.Fatal("expected error when client has no key, got nil")
	}
}

func TestSign_ClientNotFound(t *testing.T) {
	m := New()
	_, err := m.Sign(crypto.Ed25519, []byte("data"), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent client, got nil")
	}
}

func TestSign_UnknownAlgorithm(t *testing.T) {
	m := New()
	client := crypto.NewClient("test", crypto.DefaultFeatureSet())
	m.RegisterClient(client)
	m.GenerateKey("test", crypto.KeyTypeEd25519)

	_, err := m.Sign(crypto.SigningAlgorithm(99), []byte("data"), "test")
	if err == nil {
		t.Fatal("expected error for unknown signing algorithm, got nil")
	}
}

func TestSigner(t *testing.T) {
	m := New()
	s, err := m.Signer(crypto.Ed25519)
	if err != nil {
		t.Fatalf("Signer failed: %v", err)
	}
	if s.Algorithm() != crypto.Ed25519 {
		t.Fatalf("expected Ed25519 signer, got %s", s.Algorithm())
	}
}

func TestRecommendedHash(t *testing.T) {
	m := New()
	client := crypto.NewClient("test", crypto.DefaultFeatureSet())
	m.RegisterClient(client)

	alg, err := m.RecommendedHash("test")
	if err != nil {
		t.Fatalf("RecommendedHash failed: %v", err)
	}
	if alg == crypto.HashUnknown {
		t.Fatal("expected a valid hash algorithm recommendation")
	}
}

func TestRecommendedEncryption(t *testing.T) {
	m := New()
	client := crypto.NewClient("test", crypto.DefaultFeatureSet())
	m.RegisterClient(client)

	alg, err := m.RecommendedEncryption("test")
	if err != nil {
		t.Fatalf("RecommendedEncryption failed: %v", err)
	}
	if alg == crypto.EncUnknown {
		t.Fatal("expected a valid encryption algorithm recommendation")
	}
}

func TestRecommendedSigning(t *testing.T) {
	m := New()
	client := crypto.NewClient("test", crypto.DefaultFeatureSet())
	m.RegisterClient(client)

	alg, err := m.RecommendedSigning("test")
	if err != nil {
		t.Fatalf("RecommendedSigning failed: %v", err)
	}
	if alg == crypto.SignUnknown {
		t.Fatal("expected a valid signing algorithm recommendation")
	}
}

func TestAvailableAlgorithms(t *testing.T) {
	m := New()
	avail := m.AvailableAlgorithms()

	if len(avail.Hash) == 0 {
		t.Fatal("expected at least one hash algorithm")
	}
	if len(avail.Encryption) == 0 {
		t.Fatal("expected at least one encryption algorithm")
	}
	if len(avail.Signing) == 0 {
		t.Fatal("expected at least one signing algorithm")
	}
}

func TestAssignKey(t *testing.T) {
	m := New()
	client := crypto.NewClient("assignee", crypto.DefaultFeatureSet())
	m.RegisterClient(client)

	kp, err := m.KeyManager().Generate(crypto.KeyTypeEd25519)
	if err != nil {
		t.Fatalf("KeyManager.Generate failed: %v", err)
	}

	err = m.AssignKey("assignee", kp.ID)
	if err != nil {
		t.Fatalf("AssignKey failed: %v", err)
	}

	// Now sign with the assigned key.
	sig, err := m.Sign(crypto.Ed25519, []byte("data"), "assignee")
	if err != nil {
		t.Fatalf("Sign with assigned key failed: %v", err)
	}
	if len(sig) == 0 {
		t.Fatal("signature should not be empty")
	}
}

func TestGenerateKey_ClientNotFound(t *testing.T) {
	m := New()
	_, err := m.GenerateKey("nonexistent", crypto.KeyTypeEd25519)
	if err == nil {
		t.Fatal("expected error for nonexistent client, got nil")
	}
}

func TestAssignKey_ClientNotFound(t *testing.T) {
	m := New()
	err := m.AssignKey("nonexistent", "some-key-id")
	if err == nil {
		t.Fatal("expected error for nonexistent client, got nil")
	}
}

func TestRecommended_ClientNotFound(t *testing.T) {
	m := New()
	_, err := m.RecommendedHash("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent client, got nil")
	}
	_, err = m.RecommendedEncryption("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent client, got nil")
	}
	_, err = m.RecommendedSigning("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent client, got nil")
	}
}

// mockKeyManager implements crypto.KeyManager for testing.
type mockKeyManager struct{}

func (m *mockKeyManager) Generate(kt crypto.KeyType, opts ...crypto.KeyOption) (*crypto.KeyPair, error) {
	return &crypto.KeyPair{Type: kt, ID: "mock"}, nil
}
func (m *mockKeyManager) Import(kp *crypto.KeyPair) error { return nil }
func (m *mockKeyManager) Export(id string) (*crypto.KeyPair, error) {
	return &crypto.KeyPair{ID: id}, nil
}
func (m *mockKeyManager) Delete(id string) error { return nil }
func (m *mockKeyManager) List() ([]crypto.KeyEntry, error) {
	return []crypto.KeyEntry{{ID: "mock", Type: crypto.KeyTypeEd25519}}, nil
}
