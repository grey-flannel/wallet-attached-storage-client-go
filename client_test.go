package was

import "testing"

func TestClient_SpaceWithID(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, err := f.client.Space(testSpaceID)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID() != testSpaceID {
		t.Fatalf("expected %s, got %s", testSpaceID, s.ID())
	}
}

func TestClient_SpaceGeneratesID(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, err := f.client.Space("")
	if err != nil {
		t.Fatal(err)
	}
	if !IsUrnUUID(s.ID()) {
		t.Fatalf("expected urn:uuid, got %s", s.ID())
	}
}

func TestClient_SpaceWithSigner(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	s, err := f.client.Space("", WithSigner(signer))
	if err != nil {
		t.Fatal(err)
	}
	if !IsUrnUUID(s.ID()) {
		t.Fatalf("expected urn:uuid, got %s", s.ID())
	}
}

func TestClient_CloseOnlyOwnedClient(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	// f.client was given a server URL with its own http.Client.
	// Calling Close should not prevent further use since we manage the server lifecycle.
	f.client.Close()
	s, err := f.client.Space("")
	if err != nil {
		t.Fatal(err)
	}
	if !IsUrnUUID(s.ID()) {
		t.Fatalf("expected urn:uuid, got %s", s.ID())
	}
}
