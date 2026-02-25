package signing

import (
	"bytes"
	"testing"

	"github.com/leviackerman/maltose/internal/crypto"
)

func TestPGP_SignVerify(t *testing.T) {
	s := NewPGP()
	kp, err := GeneratePGPKey()
	if err != nil {
		t.Fatalf("GeneratePGPKey failed: %v", err)
	}

	data := []byte("hello, pgp maltose")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify(data, sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if !valid {
		t.Fatal("signature should be valid")
	}
}

func TestPGP_VerifyInvalid(t *testing.T) {
	s := NewPGP()
	kp, err := GeneratePGPKey()
	if err != nil {
		t.Fatalf("GeneratePGPKey failed: %v", err)
	}

	data := []byte("hello")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify([]byte("wrong data"), sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if valid {
		t.Fatal("signature should be invalid for wrong data")
	}
}

func TestPGP_Algorithm(t *testing.T) {
	s := NewPGP()
	if s.Algorithm() != crypto.PGP {
		t.Fatalf("expected PGP, got %s", s.Algorithm())
	}
}

func TestECCr1_SignVerify(t *testing.T) {
	s := NewECCr1()
	kp, err := GenerateECCr1Key()
	if err != nil {
		t.Fatalf("GenerateECCr1Key failed: %v", err)
	}

	data := []byte("hello, ecc r1 maltose")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify(data, sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if !valid {
		t.Fatal("signature should be valid")
	}
}

func TestECCr1_VerifyInvalid(t *testing.T) {
	s := NewECCr1()
	kp, err := GenerateECCr1Key()
	if err != nil {
		t.Fatalf("GenerateECCr1Key failed: %v", err)
	}

	data := []byte("hello")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify([]byte("wrong"), sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if valid {
		t.Fatal("signature should be invalid for wrong data")
	}
}

func TestECCr1_Algorithm(t *testing.T) {
	s := NewECCr1()
	if s.Algorithm() != crypto.ECCr1 {
		t.Fatalf("expected ECCr1, got %s", s.Algorithm())
	}
}

func TestECCk1_SignVerify(t *testing.T) {
	s := NewECCk1()
	kp, err := GenerateECCk1Key()
	if err != nil {
		t.Fatalf("GenerateECCk1Key failed: %v", err)
	}

	data := []byte("hello, ecc k1 maltose")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify(data, sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if !valid {
		t.Fatal("signature should be valid")
	}
}

func TestECCk1_Algorithm(t *testing.T) {
	s := NewECCk1()
	if s.Algorithm() != crypto.ECCk1 {
		t.Fatalf("expected ECCk1, got %s", s.Algorithm())
	}
}

func TestEd25519_SignVerify(t *testing.T) {
	s := NewEd25519()
	kp, err := GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}

	data := []byte("hello, ed25519 maltose")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify(data, sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if !valid {
		t.Fatal("signature should be valid")
	}
}

func TestEd25519_VerifyInvalid(t *testing.T) {
	s := NewEd25519()
	kp, err := GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}

	data := []byte("hello")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify([]byte("wrong"), sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if valid {
		t.Fatal("signature should be invalid for wrong data")
	}
}

func TestEd25519_Algorithm(t *testing.T) {
	s := NewEd25519()
	if s.Algorithm() != crypto.Ed25519 {
		t.Fatalf("expected Ed25519, got %s", s.Algorithm())
	}
}

func TestBLS_SignVerify(t *testing.T) {
	s := NewBLS()
	kp, err := GenerateBLSKey()
	if err != nil {
		t.Fatalf("GenerateBLSKey failed: %v", err)
	}

	data := []byte("hello, bls maltose")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify(data, sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if !valid {
		t.Fatal("signature should be valid")
	}
}

func TestBLS_VerifyInvalid(t *testing.T) {
	s := NewBLS()
	kp, err := GenerateBLSKey()
	if err != nil {
		t.Fatalf("GenerateBLSKey failed: %v", err)
	}

	data := []byte("hello")
	sig, err := s.Sign(data, kp)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	valid, err := s.Verify([]byte("wrong"), sig, kp)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if valid {
		t.Fatal("signature should be invalid for wrong data")
	}
}

func TestBLS_Algorithm(t *testing.T) {
	s := NewBLS()
	if s.Algorithm() != crypto.BLS {
		t.Fatalf("expected BLS, got %s", s.Algorithm())
	}
}

func TestNewSigner(t *testing.T) {
	tests := []struct {
		alg crypto.SigningAlgorithm
	}{
		{crypto.PGP},
		{crypto.ECCr1},
		{crypto.ECCk1},
		{crypto.Ed25519},
		{crypto.BLS},
	}
	for _, tt := range tests {
		s, err := NewSigner(tt.alg)
		if err != nil {
			t.Fatalf("NewSigner(%s) failed: %v", tt.alg, err)
		}
		if s.Algorithm() != tt.alg {
			t.Fatalf("expected algorithm %s, got %s", tt.alg, s.Algorithm())
		}
	}
}

func TestNewSigner_Unknown(t *testing.T) {
	_, err := NewSigner(crypto.SigningAlgorithm(99))
	if err == nil {
		t.Fatal("expected error for unknown algorithm, got nil")
	}
}

func TestGenerateKey(t *testing.T) {
	tests := []struct {
		alg     crypto.SigningAlgorithm
		keyType crypto.KeyType
	}{
		{crypto.PGP, crypto.KeyTypeRSA},
		{crypto.ECCr1, crypto.KeyTypeECCr1},
		{crypto.ECCk1, crypto.KeyTypeECCk1},
		{crypto.Ed25519, crypto.KeyTypeEd25519},
		{crypto.BLS, crypto.KeyTypeBLS},
	}
	for _, tt := range tests {
		kp, err := GenerateKey(tt.alg)
		if err != nil {
			t.Fatalf("GenerateKey(%s) failed: %v", tt.alg, err)
		}
		if kp.Type != tt.keyType {
			t.Fatalf("expected key type %s, got %s", tt.keyType, kp.Type)
		}
		if len(kp.PublicKey) == 0 {
			t.Fatal("public key should not be empty")
		}
		if len(kp.PrivateKey) == 0 {
			t.Fatal("private key should not be empty")
		}
	}
}

func TestCrossSigner_KeyCompatibility(t *testing.T) {
	// Ed25519 signer should not accept an ECC key.
	s := NewEd25519()
	kp, err := GenerateECCr1Key()
	if err != nil {
		t.Fatalf("GenerateECCr1Key failed: %v", err)
	}

	_, err = s.Sign([]byte("data"), kp)
	if err == nil {
		t.Fatal("expected error when using wrong key type with Ed25519 signer")
	}
}

func TestSignVerify_RoundTrip_AllAlgorithms(t *testing.T) {
	data := []byte("the quick brown fox jumps over the lazy dog")

	algorithms := []crypto.SigningAlgorithm{
		crypto.PGP,
		crypto.ECCr1,
		crypto.ECCk1,
		crypto.Ed25519,
		crypto.BLS,
	}

	for _, alg := range algorithms {
		s, err := NewSigner(alg)
		if err != nil {
			t.Fatalf("NewSigner(%s) failed: %v", alg, err)
		}

		kp, err := GenerateKey(alg)
		if err != nil {
			t.Fatalf("GenerateKey(%s) failed: %v", alg, err)
		}

		sig, err := s.Sign(data, kp)
		if err != nil {
			t.Fatalf("%s Sign failed: %v", alg, err)
		}

		valid, err := s.Verify(data, sig, kp)
		if err != nil {
			t.Fatalf("%s Verify failed: %v", alg, err)
		}
		if !valid {
			t.Fatalf("%s signature should be valid", alg)
		}

		// Verify with wrong data fails.
		valid, err = s.Verify([]byte("wrong data"), sig, kp)
		if err != nil {
			t.Fatalf("%s Verify (wrong data) failed: %v", alg, err)
		}
		if valid {
			t.Fatalf("%s signature should be invalid for wrong data", alg)
		}
	}
}

func TestSignVerify_EmptyData(t *testing.T) {
	algorithms := []crypto.SigningAlgorithm{
		crypto.Ed25519,
		crypto.ECCr1,
		crypto.BLS,
	}

	for _, alg := range algorithms {
		s, err := NewSigner(alg)
		if err != nil {
			t.Fatalf("NewSigner(%s) failed: %v", alg, err)
		}

		kp, err := GenerateKey(alg)
		if err != nil {
			t.Fatalf("GenerateKey(%s) failed: %v", alg, err)
		}

		sig, err := s.Sign([]byte{}, kp)
		if err != nil {
			t.Fatalf("%s Sign with empty data failed: %v", alg, err)
		}

		valid, err := s.Verify([]byte{}, sig, kp)
		if err != nil {
			t.Fatalf("%s Verify with empty data failed: %v", alg, err)
		}
		if !valid {
			t.Fatalf("%s signature for empty data should be valid", alg)
		}
	}
}

func TestBLS_Aggregation(t *testing.T) {
	// Test that two different key pairs produce different signatures.
	s := NewBLS()
	kp1, _ := GenerateBLSKey()
	kp2, _ := GenerateBLSKey()

	data := []byte("same message")
	sig1, _ := s.Sign(data, kp1)
	sig2, _ := s.Sign(data, kp2)

	if bytes.Equal(sig1, sig2) {
		t.Fatal("signatures from different keys should differ")
	}
}
