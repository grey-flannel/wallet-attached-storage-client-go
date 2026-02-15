package was

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Response wraps an HTTP response, eagerly reading the body.
type Response struct {
	status int
	header http.Header
	body   []byte
}

func newResponse(resp *http.Response) (*Response, error) {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	return &Response{
		status: resp.StatusCode,
		header: resp.Header,
		body:   body,
	}, nil
}

// Status returns the HTTP status code.
func (r *Response) Status() int {
	return r.status
}

// OK returns true if the status code is in the 2xx range.
func (r *Response) OK() bool {
	return r.status >= 200 && r.status < 300
}

// Header returns the response headers.
func (r *Response) Header() http.Header {
	return r.header
}

// Content returns the response body as bytes.
func (r *Response) Content() []byte {
	return r.body
}

// JSON unmarshals the response body into v.
func (r *Response) JSON(v any) error {
	return json.Unmarshal(r.body, v)
}

// Text returns the response body as a string.
func (r *Response) Text() string {
	return string(r.body)
}

// String returns a string representation of the response.
func (r *Response) String() string {
	return fmt.Sprintf("Response(status=%d)", r.status)
}
