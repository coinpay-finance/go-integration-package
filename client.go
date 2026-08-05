// Package coinpay is the official Go SDK for the CoinPay merchant payment
// API. It has zero third-party dependencies — everything is built on the
// Go standard library.
package coinpay

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultBaseURL is the production CoinPay API base URL used when no
// override is supplied via WithBaseURL.
const DefaultBaseURL = "https://platform.coinpay.finance/api/v1/coin-pay"

// defaultTimeout is the HTTP client timeout applied when the caller does
// not supply their own *http.Client (via WithHTTPClient) or a custom
// timeout (via WithTimeout).
const defaultTimeout = 30 * time.Second

// Client is a CoinPay API client. Construct one with NewClient.
//
// A Client is safe for concurrent use by multiple goroutines, provided the
// underlying *http.Client it wraps is (the default one, and http.Client
// itself, are).
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// clientConfig accumulates Option values before NewClient builds the final
// Client. It is kept separate from Client so that option application order
// is well-defined: an explicit WithHTTPClient always wins over WithTimeout,
// regardless of the order the options are passed in.
type clientConfig struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
}

// Option configures a Client constructed by NewClient.
type Option func(*clientConfig)

// WithBaseURL overrides the default API base URL. Use this to point the
// client at a staging or otherwise non-production environment. A trailing
// slash, if present, is trimmed.
func WithBaseURL(baseURL string) Option {
	return func(cfg *clientConfig) {
		if baseURL != "" {
			cfg.baseURL = baseURL
		}
	}
}

// WithHTTPClient overrides the underlying *http.Client used to make
// requests. When set, it takes precedence over WithTimeout — the SDK will
// not modify the timeout of a client you supply yourself, so configure it
// on the *http.Client before passing it in.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(cfg *clientConfig) {
		if httpClient != nil {
			cfg.httpClient = httpClient
		}
	}
}

// WithTimeout sets the timeout used by the client's default *http.Client.
// It has no effect if combined with WithHTTPClient, since that fully
// replaces the underlying HTTP client the SDK builds internally.
func WithTimeout(timeout time.Duration) Option {
	return func(cfg *clientConfig) {
		if timeout > 0 {
			cfg.timeout = timeout
		}
	}
}

// NewClient creates a new CoinPay API client authenticated with apiKey.
// apiKey is sent verbatim as the Authorization header value (no "Bearer"
// prefix), matching CoinPay's other official SDKs.
func NewClient(apiKey string, opts ...Option) *Client {
	cfg := &clientConfig{
		baseURL: DefaultBaseURL,
		timeout: defaultTimeout,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	httpClient := cfg.httpClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.timeout}
	}

	return &Client{
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(cfg.baseURL, "/"),
		httpClient: httpClient,
	}
}

// newRequest builds an *http.Request with the headers CoinPay's API
// requires on every call: Authorization (raw API key, no "Bearer" prefix),
// Content-Type, and Accept.
func (c *Client) newRequest(ctx context.Context, method, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return req, nil
}
