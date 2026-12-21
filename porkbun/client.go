package porkbun

import (
	"net/http"
	"time"
)

// API base URLs.
const (
	// DefaultBaseURL is the primary Porkbun API host.
	DefaultBaseURL = "https://api.porkbun.com/api/json/v3"
	// IPv4BaseURL forces the connection over IPv4 — useful when the client is
	// on an IPv6 network but must reach the API over IPv4.
	IPv4BaseURL = "https://api-ipv4.porkbun.com/api/json/v3"

	defaultUserAgent = "porctl-porkbun-go/0.1.0 (+https://github.com/maxdubrinsky/porctl)"
	defaultTimeout   = 30 * time.Second
)

// Client is a Porkbun API client. It is safe for concurrent use.
//
// Construct one with [NewClient]. Operations are grouped into services:
//
//	client.DNS     // DNS record CRUD + DNSSEC
//	client.Domains // listing, availability, nameservers, glue, URL forwarding, lifecycle
//	client.SSL     // certificate bundle retrieval
//	client.Pricing // public TLD pricing
//
// Ping and IP are available on the Client directly.
type Client struct {
	apiKey     string
	secretKey  string
	baseURL    string
	userAgent  string
	httpClient *http.Client

	DNS         *DNSService
	Domains     *DomainsService
	SSL         *SSLService
	Pricing     *PricingService
	ANS         *ANSService
	APIKey      *APIKeyService
	Aftermarket *AftermarketService
	Closeout    *CloseoutService
	Cloudflare  *CloudflareService
	Email       *EmailService
	Hosting     *HostingService
	LinkInBio   *LinkInBioService
	Sandbox     *SandboxService
	Webhook     *WebhookService
}

// Option configures a [Client].
type Option func(*Client)

// WithBaseURL overrides the API base URL (no trailing slash).
func WithBaseURL(u string) Option {
	return func(c *Client) {
		if u != "" {
			c.baseURL = u
		}
	}
}

// WithIPv4 routes requests through the IPv4-only API host ([IPv4BaseURL]).
func WithIPv4() Option {
	return func(c *Client) { c.baseURL = IPv4BaseURL }
}

// WithHTTPClient supplies a custom *http.Client (timeouts, proxies, transport).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.httpClient = h
		}
	}
}

// WithUserAgent overrides the User-Agent header sent on every request.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if ua != "" {
			c.userAgent = ua
		}
	}
}

// WithTimeout sets the per-request timeout on the default HTTP client. Ignored
// if [WithHTTPClient] is also supplied.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			c.httpClient.Timeout = d
		}
	}
}

// NewClient returns a Client authenticated with the given API key pair. Either
// or both credentials may be empty for use against public endpoints (Ping, IP,
// Pricing).
func NewClient(apiKey, secretKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		secretKey:  secretKey,
		baseURL:    DefaultBaseURL,
		userAgent:  defaultUserAgent,
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
	for _, o := range opts {
		o(c)
	}
	c.DNS = &DNSService{client: c}
	c.Domains = &DomainsService{client: c}
	c.SSL = &SSLService{client: c}
	c.Pricing = &PricingService{client: c}
	c.ANS = newANSService(c)
	c.APIKey = newAPIKeyService(c)
	c.Aftermarket = newAftermarketService(c)
	c.Closeout = newCloseoutService(c)
	c.Cloudflare = newCloudflareService(c)
	c.Email = newEmailService(c)
	c.Hosting = newHostingService(c)
	c.LinkInBio = newLinkInBioService(c)
	c.Sandbox = newSandboxService(c)
	c.Webhook = newWebhookService(c)
	return c
}
