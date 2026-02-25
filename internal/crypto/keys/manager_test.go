package keys

import (
	"testing"

	"github.com/leviackerman/maltose/internal/crypto"
)

func TestNewManager(t *testing.T) {
	m := NewManager()
	if m == nil {
		t.Fatal("NewManager returned nil")
	}
}

func TestManager_GenerateRSA(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeRSA, crypto.WithKeyBits(2048), crypto.WithKeyLabel("test-rsa"))
	if err != nil {
		t.Fatalf("Generate RSA failed: %v", err)
	}
	if kp.Type != crypto.KeyTypeRSA {
		t.Fatalf("expected RSA, got %s", kp.Type)
	}
	if len(kp.PublicKey) == 0 {
		t.Fatal("public key should not be empty")
	}
	if len(kp.PrivateKey) == 0 {
		t.Fatal("private key should not be empty")
	}
	if kp.Label != "test-rsa" {
		t.Fatalf("expected label 'test-rsa', got %q", kp.Label)
	}
	if kp.ID == "" {
		t.Fatal("key ID should not be empty")
	}
}

func TestManager_GenerateECCr1(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeECCr1)
	if err != nil {
		t.Fatalf("Generate ECCr1 failed: %v", err)
	}
	if kp.Type != crypto.KeyTypeECCr1 {
		t.Fatalf("expected ECCr1, got %s", kp.Type)
	}
}

func TestManager_GenerateECCk1(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeECCk1)
	if err != nil {
		t.Fatalf("Generate ECCk1 failed: %v", err)
	}
	if kp.Type != crypto.KeyTypeECCk1 {
		t.Fatalf("expected ECCk1, got %s", kp.Type)
	}
}

func TestManager_GenerateEd25519(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeEd25519)
	if err != nil {
		t.Fatalf("Generate Ed25519 failed: %v", err)
	}
	if kp.Type != crypto.KeyTypeEd25519 {
		t.Fatalf("expected Ed25519, got %s", kp.Type)
	}
}

func TestManager_GenerateSymmetric(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeSymmetric, crypto.WithKeyBits(256))
	if err != nil {
		t.Fatalf("Generate Symmetric failed: %v", err)
	}
	if kp.Type != crypto.KeyTypeSymmetric {
		t.Fatalf("expected Symmetric, got %s", kp.Type)
	}
	if len(kp.PrivateKey) != 32 {
		t.Fatalf("expected 32-byte symmetric key, got %d bytes", len(kp.PrivateKey))
	}
}

func TestManager_GenerateBLS(t *testing.T) {
	m := NewManager()
	_, err := m.Generate(crypto.KeyTypeBLS)
	if err == nil {
		t.Fatal("expected error for BLS generation in key manager, got nil")
	}
}

func TestManager_GenerateUnknown(t *testing.T) {
	m := NewManager()
	_, err := m.Generate(crypto.KeyType(99))
	if err == nil {
		t.Fatal("expected error for unknown key type, got nil")
	}
}

func TestManager_ImportExport(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeEd25519)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	exported, err := m.Export(kp.ID)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if exported.Type != kp.Type {
		t.Fatalf("exported key type mismatch: got %s, want %s", exported.Type, kp.Type)
	}
	if exported.ID != kp.ID {
		t.Fatalf("exported key ID mismatch: got %s, want %s", exported.ID, kp.ID)
	}
}

func TestManager_ImportNewKey(t *testing.T) {
	m := NewManager()
	kp := &crypto.KeyPair{
		Type:       crypto.KeyTypeSymmetric,
		PrivateKey: []byte("this-is-a-32-byte-symmetric-key!!"),
		Label:      "imported-symmetric",
	}

	err := m.Import(kp)
	if err != nil {
		t.Fatalf("Import failed: %v", err)
	}

	entries, err := m.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Label != "imported-symmetric" {
		t.Fatalf("expected label 'imported-symmetric', got %q", entries[0].Label)
	}
}

func TestManager_ImportDuplicate(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeEd25519)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	err = m.Import(kp)
	if err == nil {
		t.Fatal("expected error when importing duplicate key ID, got nil")
	}
}

func TestManager_ImportNil(t *testing.T) {
	m := NewManager()
	err := m.Import(nil)
	if err == nil {
		t.Fatal("expected error when importing nil, got nil")
	}
}

func TestManager_ExportNotFound(t *testing.T) {
	m := NewManager()
	_, err := m.Export("nonexistent-id")
	if err == nil {
		t.Fatal("expected error for nonexistent key, got nil")
	}
}

func TestManager_Delete(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeEd25519)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	err = m.Delete(kp.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err = m.Export(kp.ID)
	if err == nil {
		t.Fatal("expected error after deleting key, got nil")
	}
}

func TestManager_DeleteNotFound(t *testing.T) {
	m := NewManager()
	err := m.Delete("nonexistent-id")
	if err == nil {
		t.Fatal("expected error for deleting nonexistent key, got nil")
	}
}

func TestManager_List(t *testing.T) {
	m := NewManager()
	m.Generate(crypto.KeyTypeEd25519, crypto.WithKeyLabel("key1"))
	m.Generate(crypto.KeyTypeECCr1, crypto.WithKeyLabel("key2"))
	m.Generate(crypto.KeyTypeRSA, crypto.WithKeyBits(2048), crypto.WithKeyLabel("key3"))

	entries, err := m.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
}

func TestManager_ListEmpty(t *testing.T) {
	m := NewManager()
	entries, err := m.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(entries))
	}
}

func TestManager_ExportIsolation(t *testing.T) {
	m := NewManager()
	kp, err := m.Generate(crypto.KeyTypeEd25519)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	exported, _ := m.Export(kp.ID)
	exported.Label = "tampered"

	// Re-export and verify original is unchanged.
	exported2, _ := m.Export(kp.ID)
	if exported2.Label == "tampered" {
		t.Fatal("export should return a copy, not a reference")
	}
}

func TestManager_Concurrency(t *testing.T) {
	m := NewManager()
	done := make(chan bool)

	// Concurrently generate keys.
	for i := 0; i < 10; i++ {
		go func() {
			_, err := m.Generate(crypto.KeyTypeEd25519)
			if err != nil {
				t.Errorf("concurrent generate failed: %v", err)
			}
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	entries, _ := m.List()
	if len(entries) != 10 {
		t.Fatalf("expected 10 entries after concurrent generation, got %d", len(entries))
	}
}
