package was

import (
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"
)

func TestEd25519Signer_SatisfiesInterface(t *testing.T) {
	s, err := NewEd25519Signer(nil)
	if err != nil {
		t.Fatal(err)
	}
	var _ Signer = s
}

func TestEd25519Signer_GeneratesDidKeyVerificationMethodID(t *testing.T) {
	s, err := NewEd25519Signer(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.ID(), "#") {
		t.Fatal("ID should contain #")
	}
	parts := strings.SplitN(s.ID(), "#", 2)
	did, fragment := parts[0], parts[1]
	if !strings.HasPrefix(did, "did:key:z6Mk") {
		t.Fatalf("DID should start with did:key:z6Mk, got %s", did)
	}
	if !strings.HasPrefix(fragment, "z6Mk") {
		t.Fatalf("fragment should start with z6Mk, got %s", fragment)
	}
	if did != "did:key:"+fragment {
		t.Fatal("DID should equal did:key:{fragment}")
	}
}

func TestEd25519Signer_Controller(t *testing.T) {
	s, err := NewEd25519Signer(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(s.Controller(), "did:key:z6Mk") {
		t.Fatalf("controller should start with did:key:z6Mk, got %s", s.Controller())
	}
	if strings.Contains(s.Controller(), "#") {
		t.Fatal("controller should not contain #")
	}
	if !strings.HasPrefix(s.ID(), s.Controller()) {
		t.Fatal("ID should start with controller")
	}
}

func TestEd25519Signer_DeterministicFromKey(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	s1, _ := NewEd25519Signer(priv)
	s2, _ := NewEd25519Signer(priv)
	if s1.ID() != s2.ID() {
		t.Fatal("same key should produce same ID")
	}
}

func TestEd25519Signer_DifferentKeysDifferentIDs(t *testing.T) {
	s1, _ := NewEd25519Signer(nil)
	s2, _ := NewEd25519Signer(nil)
	if s1.ID() == s2.ID() {
		t.Fatal("different keys should produce different IDs")
	}
}

func TestEd25519Signer_SignVerifies(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	s, _ := NewEd25519Signer(priv)
	data := []byte("test payload")
	sig, err := s.Sign(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(sig) != 64 {
		t.Fatalf("expected 64-byte signature, got %d", len(sig))
	}
	pub := priv.Public().(ed25519.PublicKey)
	if !ed25519.Verify(pub, data, sig) {
		t.Fatal("signature should verify")
	}
}

func TestEd25519Signer_NilKeyGenerates(t *testing.T) {
	s, err := NewEd25519Signer(nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID() == "" {
		t.Fatal("should generate an ID")
	}
}
