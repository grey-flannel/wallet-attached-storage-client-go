package was

import (
	"fmt"
	"regexp"

	"github.com/google/uuid"
)

var urnUUIDRe = regexp.MustCompile(`(?i)^urn:uuid:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// IsUrnUUID returns true if s is a valid urn:uuid: string.
func IsUrnUUID(s string) bool {
	return urnUUIDRe.MatchString(s)
}

// ParseUrnUUID extracts the UUID from a urn:uuid: string.
func ParseUrnUUID(s string) (uuid.UUID, error) {
	if !IsUrnUUID(s) {
		return uuid.Nil, fmt.Errorf("invalid urn:uuid: %q", s)
	}
	return uuid.Parse(s[9:])
}

// MakeUrnUUID generates a new random urn:uuid: string.
func MakeUrnUUID() string {
	return fmt.Sprintf("urn:uuid:%s", uuid.New().String())
}

// MakeUrnUUIDFrom creates a urn:uuid: string from an existing UUID.
func MakeUrnUUIDFrom(u uuid.UUID) string {
	return fmt.Sprintf("urn:uuid:%s", u.String())
}
