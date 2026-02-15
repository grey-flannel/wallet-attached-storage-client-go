package was

import "testing"

func TestIntegration_FullLifecycle(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()

	// Create a space
	space, err := f.client.Space(testSpaceID, WithSigner(signer))
	if err != nil {
		t.Fatal(err)
	}

	// Space GET returns a collection
	resp, err := space.Get()
	if err != nil {
		t.Fatal(err)
	}
	if !resp.OK() {
		t.Fatalf("expected OK, got %d", resp.Status())
	}
	var data map[string]any
	resp.JSON(&data)
	if data["type"] != "Collection" {
		t.Fatalf("expected Collection, got %v", data["type"])
	}

	// Create a resource and write data
	resource := space.Resource("/document.txt")
	putResp, err := resource.Put([]byte("Hello, Wallet Attached Storage!"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if putResp.Status() != 204 {
		t.Fatalf("expected 204, got %d", putResp.Status())
	}

	// Read it back
	getResp, err := resource.Get()
	if err != nil {
		t.Fatal(err)
	}
	if !getResp.OK() {
		t.Fatalf("expected OK, got %d", getResp.Status())
	}
	if getResp.Status() != 200 {
		t.Fatalf("expected 200, got %d", getResp.Status())
	}
	if getResp.Text() != "Hello, Wallet Attached Storage!" {
		t.Fatalf("got %q", getResp.Text())
	}
	if getResp.Header().Get("Content-Type") != "text/plain" {
		t.Fatalf("got %q", getResp.Header().Get("Content-Type"))
	}
	if string(getResp.Content()) != "Hello, Wallet Attached Storage!" {
		t.Fatalf("content mismatch")
	}

	// Delete the resource
	delResp, err := resource.Delete()
	if err != nil {
		t.Fatal(err)
	}
	if delResp.Status() != 204 {
		t.Fatalf("expected 204, got %d", delResp.Status())
	}

	// Verify it's gone
	goneResp, err := resource.Get()
	if err != nil {
		t.Fatal(err)
	}
	if goneResp.Status() != 404 {
		t.Fatalf("expected 404, got %d", goneResp.Status())
	}
	if goneResp.OK() {
		t.Fatal("expected not OK")
	}
}

func TestIntegration_MultipleResourcesInSpace(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	space, _ := f.client.Space(testSpaceID, WithSigner(signer))

	r1 := space.Resource("/file-a")
	r2 := space.Resource("/file-b")

	r1.Put([]byte("aaa"), "text/plain")
	r2.Put([]byte("bbb"), "text/plain")

	resp1, _ := r1.Get()
	if resp1.Text() != "aaa" {
		t.Fatalf("expected aaa, got %q", resp1.Text())
	}
	resp2, _ := r2.Get()
	if resp2.Text() != "bbb" {
		t.Fatalf("expected bbb, got %q", resp2.Text())
	}

	// Deleting one doesn't affect the other
	r1.Delete()
	gone, _ := r1.Get()
	if gone.Status() != 404 {
		t.Fatalf("expected 404, got %d", gone.Status())
	}
	still, _ := r2.Get()
	if still.Text() != "bbb" {
		t.Fatalf("expected bbb, got %q", still.Text())
	}
}

func TestIntegration_PostResource(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	space, _ := f.client.Space(testSpaceID, WithSigner(signer))
	resource := space.Resource("/items")
	resp, err := resource.Post([]byte(`{"name": "test"}`), "application/json")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 201 {
		t.Fatalf("expected 201, got %d", resp.Status())
	}
}

func TestIntegration_SpaceDelete(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	space, _ := f.client.Space(testSpaceID, WithSigner(signer))
	resp, err := space.Delete()
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 204 {
		t.Fatalf("expected 204, got %d", resp.Status())
	}
}

func TestIntegration_ResponseString(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	space, _ := f.client.Space(testSpaceID)
	resp, _ := space.Get()
	if resp.String() != "Response(status=200)" {
		t.Fatalf("got %q", resp.String())
	}
}
