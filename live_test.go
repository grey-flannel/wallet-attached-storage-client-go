package was

import (
	"encoding/json"
	"net"
	"testing"
)

const liveBaseURL = "http://localhost:8080"

func skipIfNoLiveServer(t *testing.T) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", "localhost:8080", 1e9) // 1 second
	if err != nil {
		t.Skip("no WAS server on localhost:8080, skipping live test")
	}
	conn.Close()
}

func TestLive_FullLifecycle(t *testing.T) {
	skipIfNoLiveServer(t)
	baseURL := liveBaseURL

	signer, err := NewEd25519Signer(nil)
	if err != nil {
		t.Fatal(err)
	}

	client := NewClient(baseURL, nil)
	defer client.Close()

	// Provision a new space
	space, err := client.Space("", WithSigner(signer))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Space ID: %s", space.ID())
	t.Logf("Signer:   %s", signer.Controller())

	body, _ := json.Marshal(map[string]string{
		"id":         space.ID(),
		"controller": signer.Controller(),
	})
	resp, err := space.Put(body, "application/json")
	if err != nil {
		t.Fatal(err)
	}
	if !resp.OK() && resp.Status() != 204 {
		t.Fatalf("provision failed: %d", resp.Status())
	}
	t.Logf("Provision: %d", resp.Status())

	// Read back the space
	resp, err = space.Get()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Get space: %d", resp.Status())

	// Write a text resource
	greeting := space.Resource("/greeting.txt")
	resp, err = greeting.Put([]byte("Hello from the Go WAS client!"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PUT text: %d", resp.Status())

	resp, err = greeting.Get()
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text() != "Hello from the Go WAS client!" {
		t.Fatalf("got %q", resp.Text())
	}
	t.Logf("GET text: %d -> %q", resp.Status(), resp.Text())

	// Write a JSON resource
	data := space.Resource("/data.json")
	doc := map[string]string{
		"language": "Go",
		"library":  "wallet-attached-storage-client-go",
		"version":  "0.1.0",
	}
	docJSON, _ := json.Marshal(doc)
	resp, err = data.Put(docJSON, "application/json")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PUT json: %d", resp.Status())

	resp, err = data.Get()
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	resp.JSON(&got)
	t.Logf("GET json: %d -> %v", resp.Status(), got)

	// Write a binary resource
	blob := space.Resource("/blob.bin")
	payload := make([]byte, 256)
	for i := range payload {
		payload[i] = byte(i)
	}
	resp, err = blob.Put(payload, "application/octet-stream")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PUT binary: %d", resp.Status())

	resp, err = blob.Get()
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Content()) != 256 {
		t.Fatalf("expected 256 bytes, got %d", len(resp.Content()))
	}
	t.Logf("GET binary: %d -> %d bytes", resp.Status(), len(resp.Content()))

	// Delete a resource and confirm it's gone
	resp, _ = greeting.Delete()
	t.Logf("DEL text: %d", resp.Status())

	resp, _ = greeting.Get()
	t.Logf("GET deleted: %d", resp.Status())

	// Clean up: delete the space
	resp, _ = space.Delete()
	t.Logf("DEL space: %d", resp.Status())

	resp, _ = space.Get()
	t.Logf("GET deleted space: %d", resp.Status())
}
