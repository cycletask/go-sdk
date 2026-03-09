// Package cycletask provides a Go client for the CycleTask Mail Forwarding API.
//
// Create a client with your API key:
//
//	client := cycletask.New("ct_live_your_api_key")
//
// All API methods accept a context.Context for cancellation and timeout control.
// The client automatically retries requests on 429 and 5xx errors with exponential backoff.
//
// Access API resources through the service fields:
//
//	domains, err := client.Domains.List(ctx)
//	aliases, err := client.Aliases.List(ctx, nil)
//	overview, err := client.Stats.Overview(ctx)
//	status, err := client.Status.Get(ctx)
package cycletask

import (
	"net/http"
	"time"
)

// Client is the top-level CycleTask API client.
// Use [New] to create one.
type Client struct {
	// Domains provides access to domain management endpoints.
	Domains *DomainsService
	// Aliases provides access to alias management endpoints.
	Aliases *AliasesService
	// Stats provides access to statistics endpoints.
	Stats *StatsService
	// Status provides access to public status endpoints.
	Status *StatusService

	client *httpClient
}

// options holds configuration used when building a Client.
type options struct {
	baseURL    string
	timeout    time.Duration
	maxRetries int
	httpClient *http.Client
}

// Option configures a Client.
type Option func(*options)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(u string) Option {
	return func(o *options) { o.baseURL = u }
}

// WithTimeout sets the HTTP client timeout. Ignored if WithHTTPClient is also used.
func WithTimeout(d time.Duration) Option {
	return func(o *options) { o.timeout = d }
}

// WithMaxRetries sets the maximum number of retry attempts for retryable errors.
// The default is 3.
func WithMaxRetries(n int) Option {
	return func(o *options) { o.maxRetries = n }
}

// WithHTTPClient sets a custom *http.Client. When provided, WithTimeout is ignored.
func WithHTTPClient(hc *http.Client) Option {
	return func(o *options) { o.httpClient = hc }
}

// New creates a new CycleTask API client. Provide your API key and any options.
//
//	client := cycletask.New("ct_live_your_api_key")
//	client := cycletask.New("ct_live_your_api_key", cycletask.WithTimeout(10*time.Second))
func New(apiKey string, opts ...Option) *Client {
	o := &options{
		baseURL:    defaultBaseURL,
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
	}
	for _, fn := range opts {
		fn(o)
	}

	hc := newHTTPClient(apiKey, o)

	c := &Client{client: hc}
	c.Domains = &DomainsService{client: hc}
	c.Aliases = &AliasesService{client: hc}
	c.Stats = &StatsService{client: hc}
	c.Status = &StatusService{client: hc}
	return c
}
