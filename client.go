package was

import "net/http"

// Client is the entry point for a Wallet Attached Storage server.
type Client struct {
	baseURL    string
	httpClient *http.Client
	ownsClient bool
}

// NewClient creates a new WAS client. If httpClient is nil, a default
// http.Client is created (and will be closed by Close).
func NewClient(baseURL string, httpClient *http.Client) *Client {
	owns := false
	if httpClient == nil {
		httpClient = &http.Client{}
		owns = true
	}
	return &Client{
		baseURL:    baseURL,
		httpClient: httpClient,
		ownsClient: owns,
	}
}

// Space creates a Space handle. If id is empty, a new random urn:uuid is
// generated. Options can provide a default signer.
func (c *Client) Space(id string, opts ...Option) (*Space, error) {
	if id == "" {
		id = MakeUrnUUID()
	}
	o := resolveOptions(opts)
	return newSpace(c, id, o.signer)
}

// Close releases resources. If the caller provided their own http.Client,
// Close is a no-op.
func (c *Client) Close() {
	if c.ownsClient {
		c.httpClient.CloseIdleConnections()
	}
}
