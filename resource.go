package was

import (
	"bytes"
	"fmt"
	"net/http"
)

// Resource represents a resource within a WAS space, supporting GET/PUT/POST/DELETE.
type Resource struct {
	client *Client
	path   string
	signer Signer
}

// Path returns the full URL path for this resource.
func (r *Resource) Path() string {
	return r.path
}

func (r *Resource) makeHeaders(method string, opts options) (http.Header, error) {
	h := make(http.Header)
	for k, v := range opts.headers {
		h.Set(k, v)
	}
	signer := opts.signer
	if signer == nil {
		signer = r.signer
	}
	if signer != nil {
		auth, err := CreateAuthorizationHeader(signer, method, r.path)
		if err != nil {
			return nil, err
		}
		h.Set("Authorization", auth)
	}
	return h, nil
}

func (r *Resource) doRequest(method string, body []byte, contentType string, opts ...Option) (*Response, error) {
	o := resolveOptions(opts)
	h, err := r.makeHeaders(method, o)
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

	url := r.client.baseURL + r.path
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header = h

	resp, err := r.client.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	return newResponse(resp)
}

// Get retrieves the resource.
func (r *Resource) Get(opts ...Option) (*Response, error) {
	return r.doRequest("GET", nil, "", opts...)
}

// Put creates or replaces the resource content.
func (r *Resource) Put(content []byte, contentType string, opts ...Option) (*Response, error) {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return r.doRequest("PUT", content, contentType, opts...)
}

// Post sends content to the resource.
func (r *Resource) Post(content []byte, contentType string, opts ...Option) (*Response, error) {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return r.doRequest("POST", content, contentType, opts...)
}

// Delete removes the resource.
func (r *Resource) Delete(opts ...Option) (*Response, error) {
	return r.doRequest("DELETE", nil, "", opts...)
}
