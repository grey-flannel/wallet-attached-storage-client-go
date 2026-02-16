package was

import (
	"testing"

	"github.com/google/uuid"
)

func TestIsUrnUUID_Valid(t *testing.T) {
	if !IsUrnUUID("urn:uuid:f47ac10b-58cc-4372-a567-0e02b2c3d479") {
		t.Fatal("expected valid")
	}
}

func TestIsUrnUUID_ValidUppercase(t *testing.T) {
	if !IsUrnUUID("urn:uuid:F47AC10B-58CC-4372-A567-0E02B2C3D479") {
		t.Fatal("expected valid")
	}
}

func TestIsUrnUUID_MissingPrefix(t *testing.T) {
	if IsUrnUUID("f47ac10b-58cc-4372-a567-0e02b2c3d479") {
		t.Fatal("expected invalid")
	}
}

func TestIsUrnUUID_WrongPrefix(t *testing.T) {
	if IsUrnUUID("urn:oid:f47ac10b-58cc-4372-a567-0e02b2c3d479") {
		t.Fatal("expected invalid")
	}
}

func TestIsUrnUUID_Empty(t *testing.T) {
	if IsUrnUUID("") {
		t.Fatal("expected invalid")
	}
}

func TestIsUrnUUID_Truncated(t *testing.T) {
	if IsUrnUUID("urn:uuid:f47ac10b-58cc-4372") {
		t.Fatal("expected invalid")
	}
}

func TestIsUrnUUID_ExtraChars(t *testing.T) {
	if IsUrnUUID("urn:uuid:f47ac10b-58cc-4372-a567-0e02b2c3d479x") {
		t.Fatal("expected invalid")
	}
}

func TestParseUrnUUID_Roundtrip(t *testing.T) {
	urn := "urn:uuid:f47ac10b-58cc-4372-a567-0e02b2c3d479"
	u, err := ParseUrnUUID(urn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.String() != "f47ac10b-58cc-4372-a567-0e02b2c3d479" {
		t.Fatalf("got %s", u.String())
	}
}

func TestParseUrnUUID_InvalidRaises(t *testing.T) {
	_, err := ParseUrnUUID("not-a-urn")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMakeUrnUUID_Random(t *testing.T) {
	urn := MakeUrnUUID()
	if !IsUrnUUID(urn) {
		t.Fatalf("not a valid urn:uuid: %s", urn)
	}
}

func TestMakeUrnUUIDFrom(t *testing.T) {
	u, _ := uuid.Parse("f47ac10b-58cc-4372-a567-0e02b2c3d479")
	urn := MakeUrnUUIDFrom(u)
	if urn != "urn:uuid:f47ac10b-58cc-4372-a567-0e02b2c3d479" {
		t.Fatalf("got %s", urn)
	}
}

func TestMakeUrnUUID_Unique(t *testing.T) {
	a := MakeUrnUUID()
	b := MakeUrnUUID()
	if a == b {
		t.Fatal("expected unique")
	}
}
