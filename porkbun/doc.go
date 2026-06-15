// Package porkbun is a complete Go client for the Porkbun JSON API (v3).
//
// It covers the full documented surface of the API — DNS records, DNSSEC,
// nameservers, glue records, URL forwarding, SSL bundle retrieval, domain
// listing/availability/pricing, and the credit-spending domain lifecycle
// (registration, renewal, transfer-in). The authoritative source of truth is
// the OpenAPI spec at https://porkbun.com/api/json/v3/spec, vendored into the
// repository under api/openapi.json.
//
// # Authentication
//
// Every authenticated request carries an API key pair (apikey/secretapikey,
// obtained at https://porkbun.com/account/api). Credentials are injected into
// the JSON request body by the transport, so individual API methods never need
// to thread them through. Public endpoints (Ping, IP, Pricing) work with empty
// credentials.
//
// # Usage
//
//	client := porkbun.NewClient("pk1_...", "sk1_...")
//	records, err := client.DNS.List(ctx, "example.com")
//
// Operations are grouped into services hung off the Client: DNS, Domains, SSL,
// and Pricing. Ping and IP live on the Client directly.
//
// # Quirks handled for you
//
//   - Numeric fields (id, ttl, prio) come back from the API as JSON strings;
//     ttl and prio decode into [FlexInt], id stays a string (it is an opaque
//     path identifier).
//   - The pricing "coupons" field is an object when populated but an empty
//     array when not; [Coupons] tolerates both.
//   - DNS record "name" is the subdomain only on input ("www", "*", or "" for
//     the apex) but the fully-qualified name on output.
//   - A record write that collides with existing records (e.g. a CNAME where
//     MX records exist) is reported as status "SUCCESS" with an error object
//     in the id field; it is surfaced as a *[ConflictError].
package porkbun
