package was

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"

	"github.com/mr-tron/base58"
)

// Signer signs data for HTTP Signature authentication.
type Signer interface {
	// ID returns the verification method ID (e.g., did:key:z6Mk...#z6Mk...).
	ID() string
	// Sign signs the data and returns the signature bytes.
	Sign(data []byte) ([]byte, error)
}

// Ed25519Signer implements Signer using Ed25519.
type Ed25519Signer struct {
	privateKey ed25519.PrivateKey
	id         string
	controller string
}

// multicodecEd25519Pub is the multicodec prefix for Ed25519 public keys.
var multicodecEd25519Pub = []byte{0xed, 0x01}

// NewEd25519Signer creates a new Ed25519Signer. If privateKey is nil, a new
// key pair is generated.
func NewEd25519Signer(privateKey ed25519.PrivateKey) (*Ed25519Signer, error) {
	if privateKey == nil {
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generating ed25519 key: %w", err)
		}
		privateKey = priv
	}

	pubBytes := privateKey.Public().(ed25519.PublicKey)
	multikey := make([]byte, len(multicodecEd25519Pub)+len(pubBytes))
	copy(multikey, multicodecEd25519Pub)
	copy(multikey[len(multicodecEd25519Pub):], pubBytes)

	fingerprint := "z" + base58.Encode(multikey)
	controller := "did:key:" + fingerprint
	id := controller + "#" + fingerprint

	return &Ed25519Signer{
		privateKey: privateKey,
		id:         id,
		controller: controller,
	}, nil
}

// ID returns the verification method ID (did:key:z6Mk...#z6Mk...).
func (s *Ed25519Signer) ID() string {
	return s.id
}

// Controller returns the controller DID (did:key:z6Mk...).
func (s *Ed25519Signer) Controller() string {
	return s.controller
}

// Sign signs the data with Ed25519.
func (s *Ed25519Signer) Sign(data []byte) ([]byte, error) {
	return ed25519.Sign(s.privateKey, data), nil
}
