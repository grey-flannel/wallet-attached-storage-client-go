package was

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func TestBuildSignatureString_DefaultHeaders(t *testing.T) {
	result, err := BuildSignatureString(
		"GET", "/space/abc-123/my-resource",
		1700000000, 1700000030,
		"did:key:test", nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(result, "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 lines, got %d", len(lines))
	}
	if lines[0] != "(created): 1700000000" {
		t.Fatalf("line 0: %q", lines[0])
	}
	if lines[1] != "(expires): 1700000030" {
		t.Fatalf("line 1: %q", lines[1])
	}
	if lines[2] != "(key-id): did:key:test" {
		t.Fatalf("line 2: %q", lines[2])
	}
	if lines[3] != "(request-target): get /space/abc-123/my-resource" {
		t.Fatalf("line 3: %q", lines[3])
	}
}

func TestBuildSignatureString_MethodLowercased(t *testing.T) {
	result, err := BuildSignatureString("PUT", "/space/abc", 0, 0, "k", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "(request-target): put /space/abc") {
		t.Fatalf("method not lowercased: %q", result)
	}
}

func TestBuildSignatureString_CustomHeaders(t *testing.T) {
	result, err := BuildSignatureString(
		"DELETE", "/x", 1, 2, "k",
		[]string{"(created)", "(request-target)"},
	)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(result, "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if lines[0] != "(created): 1" {
		t.Fatalf("line 0: %q", lines[0])
	}
	if lines[1] != "(request-target): delete /x" {
		t.Fatalf("line 1: %q", lines[1])
	}
}

func TestBuildSignatureString_UnsupportedHeader(t *testing.T) {
	_, err := BuildSignatureString("GET", "/", 0, 0, "k", []string{"host"})
	if err == nil {
		t.Fatal("expected error for unsupported header")
	}
}

func TestCreateAuthorizationHeader_Format(t *testing.T) {
	signer, _ := NewEd25519Signer(nil)
	header, err := CreateAuthorizationHeader(
		signer, "GET", "/space/abc-123/resource",
		WithCreatedAt(1700000000), WithExpiresAt(1700000030),
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(header, "Signature ") {
		t.Fatalf("should start with Signature: %q", header)
	}
	if !strings.Contains(header, `keyId="`+signer.ID()+`"`) {
		t.Fatal("missing keyId")
	}
	if !strings.Contains(header, `headers="(created) (expires) (key-id) (request-target)"`) {
		t.Fatal("missing headers param")
	}
	if !strings.Contains(header, `created="1700000000"`) {
		t.Fatal("missing created")
	}
	if !strings.Contains(header, `expires="1700000030"`) {
		t.Fatal("missing expires")
	}
	if !strings.Contains(header, `signature="`) {
		t.Fatal("missing signature")
	}
}

func TestCreateAuthorizationHeader_SignatureVerifies(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := NewEd25519Signer(priv)

	header, err := CreateAuthorizationHeader(
		signer, "PUT", "/space/test-uuid/data",
		WithCreatedAt(1700000000), WithExpiresAt(1700000030),
	)
	if err != nil {
		t.Fatal(err)
	}

	// Extract signature from header
	sigStart := strings.Index(header, `signature="`) + len(`signature="`)
	sigEnd := strings.Index(header[sigStart:], `"`) + sigStart
	sigB64 := header[sigStart:sigEnd]

	// Restore padding and decode
	padded := sigB64 + strings.Repeat("=", (4-len(sigB64)%4)%4)
	sigBytes, err := base64.RawURLEncoding.DecodeString(padded)
	if err != nil {
		// Try with URLEncoding (padded)
		sigBytes, err = base64.URLEncoding.DecodeString(padded)
		if err != nil {
			t.Fatalf("decoding signature: %v", err)
		}
	}

	// Reconstruct what was signed
	sigString, _ := BuildSignatureString(
		"PUT", "/space/test-uuid/data",
		1700000000, 1700000030,
		signer.ID(), nil,
	)

	pub := priv.Public().(ed25519.PublicKey)
	if !ed25519.Verify(pub, []byte(sigString), sigBytes) {
		t.Fatal("signature should verify")
	}
}

func TestCreateAuthorizationHeader_DefaultExpirationWindow(t *testing.T) {
	signer, _ := NewEd25519Signer(nil)
	header, err := CreateAuthorizationHeader(signer, "GET", "/")
	if err != nil {
		t.Fatal(err)
	}

	// Extract created and expires
	createdIdx := strings.Index(header, `created="`) + len(`created="`)
	createdEnd := strings.Index(header[createdIdx:], `"`) + createdIdx
	created := header[createdIdx:createdEnd]

	expiresIdx := strings.LastIndex(header, `expires="`) + len(`expires="`)
	expiresEnd := strings.Index(header[expiresIdx:], `"`) + expiresIdx
	expires := header[expiresIdx:expiresEnd]

	var c, e int64
	fmt.Sscanf(created, "%d", &c)
	fmt.Sscanf(expires, "%d", &e)

	if e-c != 30 {
		t.Fatalf("expected 30-second window, got %d", e-c)
	}
}
