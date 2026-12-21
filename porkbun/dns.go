package porkbun

import (
	"context"
	"encoding/json"
	"fmt"
)

// DNSService manages DNS records for a domain.
type DNSService struct {
	client *Client
}

// Record is a DNS record as returned by the API.
//
// Note the asymmetry with [RecordInput]: on read, Name is fully-qualified
// (e.g. "www.example.com"); on write, you supply only the subdomain.
type Record struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Content string  `json:"content"`
	TTL     FlexInt `json:"ttl"`
	Prio    FlexInt `json:"prio"`
	Notes   string  `json:"notes"`
}

// RecordInput is the payload for creating or editing a record by ID.
//
// Name is the subdomain portion only — "www" for www.example.com, "*" for a
// wildcard, and "" (omitted) for the apex domain. Do not include the domain.
// TTL of 0 means "use the account minimum" (typically 600s). Prio applies to
// MX and SRV records.
type RecordInput struct {
	Name    string `json:"name,omitempty"`
	Type    string `json:"type"`
	Content string `json:"content"`
	TTL     int    `json:"ttl,omitempty"`
	Prio    *int   `json:"prio,omitempty"`
	Notes   string `json:"notes,omitempty"`
}

// RecordContent is the payload for the *ByNameType edit variant, where the
// record type and subdomain are taken from the path rather than the body.
type RecordContent struct {
	Content string `json:"content"`
	TTL     int    `json:"ttl,omitempty"`
	Prio    *int   `json:"prio,omitempty"`
	Notes   string `json:"notes,omitempty"`
}

type recordsResponse struct {
	apiStatus
	Cloudflare string   `json:"cloudflare"`
	Records    []Record `json:"records"`
}

// List returns all editable DNS records for the domain. SOA and Porkbun's
// default NS records are excluded by the API.
func (s *DNSService) List(ctx context.Context, domain string) ([]Record, error) {
	var r recordsResponse
	if err := s.client.do(ctx, "/dns/retrieve/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return r.Records, nil
}

// Get returns a single DNS record by its numeric ID.
func (s *DNSService) Get(ctx context.Context, domain, id string) (*Record, error) {
	var r recordsResponse
	if err := s.client.do(ctx, "/dns/retrieve/"+seg(domain)+"/"+seg(id), nil, &r); err != nil {
		return nil, err
	}
	if len(r.Records) == 0 {
		return nil, fmt.Errorf("porkbun: DNS record %s not found for %s", id, domain)
	}
	return &r.Records[0], nil
}

// ListByNameType returns all records matching a subdomain and record type. Pass
// an empty subdomain to match the apex domain.
func (s *DNSService) ListByNameType(ctx context.Context, domain, recordType, subdomain string) ([]Record, error) {
	var r recordsResponse
	if err := s.client.do(ctx, dnsByNameTypePath("retrieveByNameType", domain, recordType, subdomain), nil, &r); err != nil {
		return nil, err
	}
	return r.Records, nil
}

// writeResponse is the envelope for record-writing calls. The id field is
// kept raw because Porkbun overloads it: normally the new record's numeric
// ID, but on a collision with existing records it is an error object inside
// an otherwise "SUCCESS" response (see [ConflictError]).
type writeResponse struct {
	apiStatus
	ID json.RawMessage `json:"id"`
}

// Create adds a DNS record and returns its new numeric ID. If the record
// cannot coexist with records already present at that name, the error is a
// *[ConflictError] listing them.
func (s *DNSService) Create(ctx context.Context, domain string, in RecordInput) (string, []string, error) {
	var r writeResponse
	if err := s.client.do(ctx, "/dns/create/"+seg(domain), in, &r); err != nil {
		return "", nil, err
	}
	if err := conflictFromID(r.ID); err != nil {
		return "", nil, err
	}
	var id json.Number
	if err := json.Unmarshal(r.ID, &id); err != nil {
		return "", nil, fmt.Errorf("porkbun: decode record id from /dns/create response: %w", err)
	}
	return id.String(), r.Warnings, nil
}

// Edit replaces a DNS record identified by its numeric ID. If the edited
// record cannot coexist with records already present at that name, the error
// is a *[ConflictError] listing them.
func (s *DNSService) Edit(ctx context.Context, domain, id string, in RecordInput) ([]string, error) {
	var r writeResponse
	if err := s.client.do(ctx, "/dns/edit/"+seg(domain)+"/"+seg(id), in, &r); err != nil {
		return nil, err
	}
	return r.Warnings, conflictFromID(r.ID)
}

// EditByNameType replaces the content of every record matching a subdomain and
// record type. Pass an empty subdomain to match the apex domain.
func (s *DNSService) EditByNameType(ctx context.Context, domain, recordType, subdomain string, in RecordContent) ([]string, error) {
	var r writeResponse
	if err := s.client.do(ctx, dnsByNameTypePath("editByNameType", domain, recordType, subdomain), in, &r); err != nil {
		return nil, err
	}
	return r.Warnings, conflictFromID(r.ID)
}

// Delete removes a DNS record by its numeric ID.
func (s *DNSService) Delete(ctx context.Context, domain, id string) ([]string, error) {
	var r apiStatus
	if err := s.client.do(ctx, "/dns/delete/"+seg(domain)+"/"+seg(id), nil, &r); err != nil {
		return nil, err
	}
	return r.Warnings, nil
}

// DeleteByNameType removes every record matching a subdomain and record type.
// Pass an empty subdomain to match the apex domain.
func (s *DNSService) DeleteByNameType(ctx context.Context, domain, recordType, subdomain string) ([]string, error) {
	var r apiStatus
	if err := s.client.do(ctx, dnsByNameTypePath("deleteByNameType", domain, recordType, subdomain), nil, &r); err != nil {
		return nil, err
	}
	return r.Warnings, nil
}

func dnsByNameTypePath(op, domain, recordType, subdomain string) string {
	p := "/dns/" + op + "/" + seg(domain) + "/" + seg(recordType)
	if subdomain != "" {
		p += "/" + seg(subdomain)
	}
	return p
}
