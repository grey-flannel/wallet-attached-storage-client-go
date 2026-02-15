package was

import "testing"

func TestResource_GetNotFound(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	r := s.Resource("/nonexistent")
	resp, err := r.Get()
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 404 {
		t.Fatalf("expected 404, got %d", resp.Status())
	}
	if resp.OK() {
		t.Fatal("expected not OK")
	}
}

func TestResource_PutAndGet(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	r := s.Resource("/my-data")

	putResp, err := r.Put([]byte("hello world"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if putResp.Status() != 204 {
		t.Fatalf("expected 204, got %d", putResp.Status())
	}

	getResp, err := r.Get()
	if err != nil {
		t.Fatal(err)
	}
	if !getResp.OK() {
		t.Fatalf("expected OK, got %d", getResp.Status())
	}
	if string(getResp.Content()) != "hello world" {
		t.Fatalf("got %q", getResp.Content())
	}
	if getResp.Text() != "hello world" {
		t.Fatalf("got %q", getResp.Text())
	}
	if getResp.Header().Get("Content-Type") != "text/plain" {
		t.Fatalf("got %q", getResp.Header().Get("Content-Type"))
	}
}

func TestResource_Post(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	r := s.Resource("/items")
	resp, err := r.Post([]byte(`{"key": "value"}`), "application/json")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 201 {
		t.Fatalf("expected 201, got %d", resp.Status())
	}
}

func TestResource_Delete(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	r := s.Resource("/to-delete")
	r.Put([]byte("data"), "application/octet-stream")

	resp, err := r.Delete()
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 204 {
		t.Fatalf("expected 204, got %d", resp.Status())
	}

	// Confirm it's gone
	getResp, _ := r.Get()
	if getResp.Status() != 404 {
		t.Fatalf("expected 404, got %d", getResp.Status())
	}
}

func TestResource_PathProperty(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID)
	r := s.Resource("/test-path")
	if r.Path() != "/space/f47ac10b-58cc-4372-a567-0e02b2c3d479/test-path" {
		t.Fatalf("got %s", r.Path())
	}
}

func TestResource_GetWithSigner(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	s, _ := f.client.Space(testSpaceID, WithSigner(signer))
	r := s.Resource("/data")
	r.Put([]byte("signed content"), "text/plain")
	resp, err := r.Get()
	if err != nil {
		t.Fatal(err)
	}
	if !resp.OK() {
		t.Fatalf("expected OK, got %d", resp.Status())
	}
}

func TestResource_PutWithSigner(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	s, _ := f.client.Space(testSpaceID, WithSigner(signer))
	r := s.Resource("/data")
	resp, err := r.Put([]byte("content"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 204 {
		t.Fatalf("expected 204, got %d", resp.Status())
	}
}

func TestResource_DeleteWithSigner(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	signer := testSigner()
	s, _ := f.client.Space(testSpaceID, WithSigner(signer))
	r := s.Resource("/data")
	r.Put([]byte("content"), "text/plain")
	resp, err := r.Delete()
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 204 {
		t.Fatalf("expected 204, got %d", resp.Status())
	}
}

func TestResource_PerMethodSignerOverride(t *testing.T) {
	f := newTestFixture()
	defer f.close()

	s, _ := f.client.Space(testSpaceID) // no default signer
	r := s.Resource("/data")

	signer := testSigner()
	resp, err := r.Put([]byte("data"), "application/octet-stream", WithSigner(signer))
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 204 {
		t.Fatalf("expected 204, got %d", resp.Status())
	}
}
