package was

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func makeHTTPResponse(status int, body string, headers map[string]string) *http.Response {
	h := http.Header{}
	for k, v := range headers {
		h.Set(k, v)
	}
	return &http.Response{
		StatusCode: status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestResponse_Status(t *testing.T) {
	resp, err := newResponse(makeHTTPResponse(200, "ok", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status() != 200 {
		t.Fatalf("expected 200, got %d", resp.Status())
	}
}

func TestResponse_OK_True(t *testing.T) {
	for _, code := range []int{200, 201, 204, 299} {
		resp, _ := newResponse(makeHTTPResponse(code, "", nil))
		if !resp.OK() {
			t.Fatalf("expected OK for %d", code)
		}
	}
}

func TestResponse_OK_False(t *testing.T) {
	for _, code := range []int{400, 404, 500} {
		resp, _ := newResponse(makeHTTPResponse(code, "", nil))
		if resp.OK() {
			t.Fatalf("expected not OK for %d", code)
		}
	}
}

func TestResponse_Content(t *testing.T) {
	resp, _ := newResponse(makeHTTPResponse(200, "hello world", nil))
	if string(resp.Content()) != "hello world" {
		t.Fatalf("got %q", resp.Content())
	}
}

func TestResponse_Text(t *testing.T) {
	resp, _ := newResponse(makeHTTPResponse(200, "hello world", nil))
	if resp.Text() != "hello world" {
		t.Fatalf("got %q", resp.Text())
	}
}

func TestResponse_JSON(t *testing.T) {
	resp, _ := newResponse(makeHTTPResponse(200, `{"key":"value"}`, map[string]string{
		"Content-Type": "application/json",
	}))
	var m map[string]string
	if err := resp.JSON(&m); err != nil {
		t.Fatal(err)
	}
	if m["key"] != "value" {
		t.Fatalf("got %v", m)
	}
}

func TestResponse_String(t *testing.T) {
	resp, _ := newResponse(makeHTTPResponse(200, "", nil))
	if resp.String() != "Response(status=200)" {
		t.Fatalf("got %q", resp.String())
	}
}

func TestResponse_Headers(t *testing.T) {
	resp, _ := newResponse(makeHTTPResponse(200, "", map[string]string{
		"Content-Type": "text/plain",
	}))
	if resp.Header().Get("Content-Type") != "text/plain" {
		t.Fatalf("got %q", resp.Header().Get("Content-Type"))
	}
}
