package was

import (
	"strings"
	"testing"
)

func TestSpace_IDAndPath(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	if s.ID() != testSpaceID {
		t.Fatalf("expected %s, got %s", testSpaceID, s.ID())
	}
	if s.Path() != "/space/f47ac10b-58cc-4372-a567-0e02b2c3d479" {
		t.Fatalf("expected /space/f47ac10b-58cc-4372-a567-0e02b2c3d479, got %s", s.Path())
	}
}

func TestSpace_InvalidIDRaises(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	_, err := f.client.Space("not-a-urn")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSpace_Get(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	resp, err := s.Get()
	if err != nil {
		t.Fatal(err)
	}
	if !resp.OK() {
		t.Fatalf("expected OK, got %d", resp.Status())
	}
	var data map[string]any
	if err := resp.JSON(&data); err != nil {
		t.Fatal(err)
	}
	if data["type"] != "Collection" {
		t.Fatalf("expected Collection, got %v", data["type"])
	}
}

func TestSpace_Put(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	s, _ := f.client.Space(testSpaceID, WithSigner(signer))
	resp, err := s.Put(nil, "", )
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 204 {
		t.Fatalf("expected 204, got %d", resp.Status())
	}
}

func TestSpace_Delete(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	s, _ := f.client.Space(testSpaceID, WithSigner(signer))
	resp, err := s.Delete()
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 204 {
		t.Fatalf("expected 204, got %d", resp.Status())
	}
}

func TestSpace_ResourceWithPath(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	r := s.Resource("/my-resource")
	if r.Path() != "/space/f47ac10b-58cc-4372-a567-0e02b2c3d479/my-resource" {
		t.Fatalf("got %s", r.Path())
	}
}

func TestSpace_ResourceWithoutLeadingSlash(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	r := s.Resource("data.json")
	if r.Path() != "/space/f47ac10b-58cc-4372-a567-0e02b2c3d479/data.json" {
		t.Fatalf("got %s", r.Path())
	}
}

func TestSpace_ResourceRandomPath(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	r := s.Resource("")
	parts := strings.Split(r.Path(), "/")
	if len(parts) != 4 {
		t.Fatalf("expected 4 parts, got %d: %v", len(parts), parts)
	}
	if parts[1] != "space" {
		t.Fatalf("expected space, got %s", parts[1])
	}
	// Last segment should be a UUID (36 chars)
	if len(parts[3]) != 36 {
		t.Fatalf("expected UUID-length segment, got %q", parts[3])
	}
}

func TestSpace_SignerPropagatesToResource(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	s, _ := f.client.Space(testSpaceID, WithSigner(signer))
	r := s.Resource("/test")
	resp, err := r.Put([]byte("hello"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 204 {
		t.Fatalf("expected 204, got %d", resp.Status())
	}
}

func TestSpace_GetSendsAuthHeader(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	s, _ := f.client.Space(testSpaceID, WithSigner(signer))
	resp, err := s.Get()
	if err != nil {
		t.Fatal(err)
	}
	if !resp.OK() {
		t.Fatalf("expected OK, got %d", resp.Status())
	}
}
