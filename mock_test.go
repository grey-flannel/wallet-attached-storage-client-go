package was

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// mockStore is an in-memory WAS server mock.
type mockStore struct {
	mu    sync.RWMutex
	items map[string]storeEntry
}

type storeEntry struct {
	body        []byte
	contentType string
}

func newMockStore() *mockStore {
	return &mockStore{items: make(map[string]storeEntry)}
}

func (s *mockStore) handler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch r.Method {
	case "PUT":
		body, _ := io.ReadAll(r.Body)
		ct := r.Header.Get("Content-Type")
		if ct == "" {
			ct = "application/octet-stream"
		}
		s.mu.Lock()
		s.items[path] = storeEntry{body: body, contentType: ct}
		s.mu.Unlock()
		w.WriteHeader(204)

	case "POST":
		body, _ := io.ReadAll(r.Body)
		ct := r.Header.Get("Content-Type")
		if ct == "" {
			ct = "application/octet-stream"
		}
		s.mu.Lock()
		s.items[path] = storeEntry{body: body, contentType: ct}
		s.mu.Unlock()
		w.WriteHeader(201)

	case "GET":
		s.mu.RLock()
		entry, ok := s.items[path]
		s.mu.RUnlock()
		if ok {
			w.Header().Set("Content-Type", entry.contentType)
			w.WriteHeader(200)
			w.Write(entry.body)
			return
		}
		// Space GET returns an empty collection
		if strings.HasPrefix(path, "/space/") && strings.Count(path, "/") == 2 {
			collection := map[string]any{
				"type":       "Collection",
				"totalItems": 0,
				"items":      []any{},
			}
			data, _ := json.Marshal(collection)
			w.Header().Set("Content-Type", "application/activity+json")
			w.WriteHeader(200)
			w.Write(data)
			return
		}
		w.WriteHeader(404)

	case "DELETE":
		s.mu.Lock()
		_, ok := s.items[path]
		if ok {
			delete(s.items, path)
			s.mu.Unlock()
			w.WriteHeader(204)
			return
		}
		s.mu.Unlock()
		// Space DELETE always succeeds
		if strings.HasPrefix(path, "/space/") && strings.Count(path, "/") == 2 {
			w.WriteHeader(204)
			return
		}
		w.WriteHeader(404)

	default:
		w.WriteHeader(405)
	}
}

// testFixture holds a mock server and client for testing.
type testFixture struct {
	server *httptest.Server
	client *Client
	store  *mockStore
}

func newTestFixture() *testFixture {
	store := newMockStore()
	server := httptest.NewServer(http.HandlerFunc(store.handler))
	client := NewClient(server.URL, nil)
	return &testFixture{
		server: server,
		client: client,
		store:  store,
	}
}

func (f *testFixture) close() {
	f.client.Close()
	f.server.Close()
}

func testSigner() *Ed25519Signer {
	s, _ := NewEd25519Signer(nil)
	return s
}

const testSpaceID = "urn:uuid:f47ac10b-58cc-4372-a567-0e02b2c3d479"
