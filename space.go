package was

import (
	"bytes"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

// Space represents a WAS storage space identified by a urn:uuid.
type Space struct {
	client *Client
	id     string
	uuid   uuid.UUID
	path   string
	signer Signer
}

func newSpace(c *Client, id string, signer Signer) (*Space, error) {
	if !IsUrnUUID(id) {
		return nil, fmt.Errorf("expected a urn:uuid, got %q", id)
	}
	u, err := ParseUrnUUID(id)
	if err != nil {
		return nil, err
	}
	return &Space{
		client: c,
		id:     id,
		uuid:   u,
		path:   fmt.Sprintf("/space/%s", u.String()),
		signer: signer,
	}, nil
}

// ID returns the urn:uuid identifier for this space.
func (s *Space) ID() string {
	return s.id
}

// Path returns the URL path for this space (e.g. /space/{uuid}).
func (s *Space) Path() string {
	return s.path
}

func (s *Space) makeHeaders(method string, opts options) (http.Header, error) {
	h := make(http.Header)
	for k, v := range opts.headers {
		h.Set(k, v)
	}
	signer := opts.signer
	if signer == nil {
		signer = s.signer
	}
	if signer != nil {
		auth, err := CreateAuthorizationHeader(signer, method, s.path)
		if err != nil {
			return nil, err
		}
		h.Set("Authorization", auth)
	}
	return h, nil
}

func (s *Space) doRequest(method string, body []byte, contentType string, opts ...Option) (*Response, error) {
	o := resolveOptions(opts)
	h, err := s.makeHeaders(method, o)
	if err != nil {
		return nil, err
	}

	var reqBody *bytes.Reader
	if body != nil {
		reqBody = bytes.NewReader(body)
		if contentType != "" {
			h.Set("Content-Type", contentType)
		}
	} else {
		reqBody = bytes.NewReader(nil)
	}

	url := s.client.baseURL + s.path
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header = h

	resp, err := s.client.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	return newResponse(resp)
}

// Get retrieves the space metadata.
func (s *Space) Get(opts ...Option) (*Response, error) {
	return s.doRequest("GET", nil, "", opts...)
}

// Put creates or updates the space.
func (s *Space) Put(content []byte, contentType string, opts ...Option) (*Response, error) {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return s.doRequest("PUT", content, contentType, opts...)
}

// Delete removes the space.
func (s *Space) Delete(opts ...Option) (*Response, error) {
	return s.doRequest("DELETE", nil, "", opts...)
}

// Resource creates a Resource within this space. If path is empty, a random
// UUID path is generated. Options can provide a signer override.
func (s *Space) Resource(path string, opts ...Option) *Resource {
	o := resolveOptions(opts)
	if path == "" {
		path = "/" + uuid.New().String()
	} else if path[0] != '/' {
		path = "/" + path
	}
	signer := o.signer
	if signer == nil {
		signer = s.signer
	}
	return &Resource{
		client: s.client,
		path:   s.path + path,
		signer: signer,
	}
}
