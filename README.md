# wallet-attached-storage-client-go

Go client library for the [Wallet Attached Storage](https://wallet.storage) specification.

Implements Ed25519-signed HTTP requests using [Cavage draft-12 HTTP Signatures](https://tools.ietf.org/html/draft-cavage-http-signatures-12).

## Install

```bash
go get github.com/grey-flannel/wallet-attached-storage-client-go
```

## Usage

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"

    was "github.com/grey-flannel/wallet-attached-storage-client-go"
)

func main() {
    signer, err := was.NewEd25519Signer(nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Signer ID:  %s\n", signer.ID())
    fmt.Printf("Controller: %s\n", signer.Controller())

    client := was.NewClient("http://localhost:8080", nil)
    defer client.Close()

    // Provision a new space
    space, err := client.Space("", was.WithSigner(signer))
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Space ID:   %s\n", space.ID())

    body, _ := json.Marshal(map[string]string{
        "id":         space.ID(),
        "controller": signer.Controller(),
    })
    resp, err := space.Put(body, "application/json")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Provision:  %d\n", resp.Status())

    // Write a resource
    greeting := space.Resource("/greeting.txt")
    resp, _ = greeting.Put([]byte("Hello from Go!"), "text/plain")
    fmt.Printf("PUT text:   %d\n", resp.Status())

    // Read it back
    resp, _ = greeting.Get()
    fmt.Printf("GET text:   %d -> %q\n", resp.Status(), resp.Text())

    // Clean up
    greeting.Delete()
    space.Delete()
}
```

## API

### Client

- `was.NewClient(baseURL string, httpClient *http.Client) *Client` — create a client (nil httpClient = default)
- `client.Space(id string, opts ...Option) (*Space, error)` — create a space handle (empty id = generate)
- `client.Close()` — release resources (no-op if caller provided httpClient)

### Space

- `space.ID() string` — urn:uuid identifier
- `space.Path() string` — URL path (`/space/{uuid}`)
- `space.Get/Put/Delete(opts ...Option) (*Response, error)` — CRUD operations
- `space.Resource(path string, opts ...Option) *Resource` — create a resource within this space

### Resource

- `resource.Path() string` — full URL path
- `resource.Get/Put/Post/Delete(opts ...Option) (*Response, error)` — CRUD operations

### Response

- `response.Status() int` — HTTP status code
- `response.OK() bool` — true if 2xx
- `response.Header() http.Header` — response headers
- `response.Content() []byte` — body as bytes
- `response.Text() string` — body as string
- `response.JSON(v any) error` — unmarshal body into v

### Signer

- `was.NewEd25519Signer(privateKey ed25519.PrivateKey) (*Ed25519Signer, error)` — nil = generate key
- `signer.ID() string` — did:key verification method ID
- `signer.Controller() string` — did:key controller DID

### Options

- `was.WithSigner(s Signer)` — set signer for a request
- `was.WithHeaders(h map[string]string)` — set additional headers

## Testing

```bash
go test ./...                    # unit + integration tests
go test -run TestLive -v         # live tests (requires WAS server on localhost:8080)
```

## License

MIT
