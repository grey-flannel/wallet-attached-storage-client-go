package was

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

var defaultIncludeHeaders = []string{
	"(created)",
	"(expires)",
	"(key-id)",
	"(request-target)",
}

const expirationSeconds = 30

// BuildSignatureString builds the plaintext string to be signed per Cavage draft-12.
// Each pseudo-header produces one "name: value" line; lines are joined with "\n".
func BuildSignatureString(method, path string, created, expires int64, keyID string, includeHeaders []string) (string, error) {
	if includeHeaders == nil {
		includeHeaders = defaultIncludeHeaders
	}
	parts := make([]string, 0, len(includeHeaders))
	for _, h := range includeHeaders {
		switch h {
		case "(created)":
			parts = append(parts, fmt.Sprintf("(created): %d", created))
		case "(expires)":
			parts = append(parts, fmt.Sprintf("(expires): %d", expires))
		case "(key-id)":
			parts = append(parts, fmt.Sprintf("(key-id): %s", keyID))
		case "(request-target)":
			parts = append(parts, fmt.Sprintf("(request-target): %s %s", strings.ToLower(method), path))
		default:
			return "", fmt.Errorf("unsupported pseudo-header: %q", h)
		}
	}
	return strings.Join(parts, "\n"), nil
}

// CreateAuthorizationHeader creates a full Authorization header value using
// HTTP Signatures (Cavage draft-12).
func CreateAuthorizationHeader(signer Signer, method, rawURL string, opts ...SignatureOption) (string, error) {
	var cfg signatureConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	now := time.Now().Unix()
	created := now
	if cfg.createdAt != nil {
		created = *cfg.createdAt
	}
	expires := now + expirationSeconds
	if cfg.expiresAt != nil {
		expires = *cfg.expiresAt
	}

	headers := defaultIncludeHeaders
	if cfg.headers != nil {
		headers = cfg.headers
	}

	keyID := signer.ID()

	sigString, err := BuildSignatureString(method, rawURL, created, expires, keyID, headers)
	if err != nil {
		return "", err
	}

	sigBytes, err := signer.Sign([]byte(sigString))
	if err != nil {
		return "", fmt.Errorf("signing: %w", err)
	}

	sigB64 := base64.RawURLEncoding.EncodeToString(sigBytes)
	headersParam := strings.Join(headers, " ")

	return fmt.Sprintf(
		`Signature keyId="%s",headers="%s",signature="%s",created="%d",expires="%d"`,
		keyID, headersParam, sigB64, created, expires,
	), nil
}
