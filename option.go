package was

// Option configures per-request behavior for Space and Resource methods.
type Option func(*options)

type options struct {
	signer  Signer
	headers map[string]string
}

// WithSigner sets the signer for a request, overriding any inherited signer.
func WithSigner(s Signer) Option {
	return func(o *options) {
		o.signer = s
	}
}

// WithHeaders sets additional HTTP headers for a request.
func WithHeaders(h map[string]string) Option {
	return func(o *options) {
		o.headers = h
	}
}

func resolveOptions(opts []Option) options {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// SignatureOption configures HTTP Signature creation.
type SignatureOption func(*signatureConfig)

type signatureConfig struct {
	createdAt *int64
	expiresAt *int64
	headers   []string
}

// WithCreatedAt sets the created timestamp for the signature.
func WithCreatedAt(t int64) SignatureOption {
	return func(c *signatureConfig) {
		c.createdAt = &t
	}
}

// WithExpiresAt sets the expires timestamp for the signature.
func WithExpiresAt(t int64) SignatureOption {
	return func(c *signatureConfig) {
		c.expiresAt = &t
	}
}

// WithSignatureHeaders sets the list of pseudo-headers to include in the signature.
func WithSignatureHeaders(h []string) SignatureOption {
	return func(c *signatureConfig) {
		c.headers = h
	}
}
