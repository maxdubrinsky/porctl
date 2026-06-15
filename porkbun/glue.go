package porkbun

import (
	"context"
	"encoding/json"
	"fmt"
)

// GlueRecord is a glue record (host object) registered under a domain, as
// returned by [DomainsService.GetGlue].
//
// A glue record lets a nameserver live at a subdomain of the domain it serves
// (e.g. ns1.example.com), supplying the IP addresses the registry hands out so
// resolution doesn't loop. Host is the fully-qualified hostname; the IP lists
// are split into IPv4 (V4) and IPv6 (V6).
type GlueRecord struct {
	Host string   `json:"host"`
	V4   []string `json:"v4"`
	V6   []string `json:"v6"`
}

// IPs returns every address for the record, IPv4 followed by IPv6.
func (g GlueRecord) IPs() []string {
	ips := make([]string, 0, len(g.V4)+len(g.V6))
	ips = append(ips, g.V4...)
	ips = append(ips, g.V6...)
	return ips
}

// UnmarshalJSON decodes the API's positional ["host", {"v4":[...],"v6":[...]}]
// tuple into the struct's named fields.
func (g *GlueRecord) UnmarshalJSON(b []byte) error {
	var tuple []json.RawMessage
	if err := json.Unmarshal(b, &tuple); err != nil {
		return err
	}
	if len(tuple) < 2 {
		return fmt.Errorf("porkbun: glue record must be a [host, ips] pair, got %d element(s)", len(tuple))
	}
	if err := json.Unmarshal(tuple[0], &g.Host); err != nil {
		return err
	}
	var ips struct {
		V4 []string `json:"v4"`
		V6 []string `json:"v6"`
	}
	if err := json.Unmarshal(tuple[1], &ips); err != nil {
		return err
	}
	g.V4 = ips.V4
	g.V6 = ips.V6
	return nil
}

// GetGlue returns every glue record (host object) registered under the domain.
func (s *DomainsService) GetGlue(ctx context.Context, domain string) ([]GlueRecord, error) {
	var r struct {
		apiStatus
		Hosts []GlueRecord `json:"hosts"`
	}
	if err := s.client.do(ctx, "/domain/getGlue/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return r.Hosts, nil
}

// CreateGlue registers a glue record for host (the subdomain label only — "ns1"
// for ns1.example.com) pointing at the given IP addresses, which may be a mix
// of IPv4 and IPv6.
func (s *DomainsService) CreateGlue(ctx context.Context, domain, host string, ips []string) error {
	return s.client.do(ctx, "/domain/createGlue/"+seg(domain)+"/"+seg(host), map[string]any{"ips": ips}, nil)
}

// UpdateGlue replaces the IP addresses of host's glue record with the supplied
// list. host is the subdomain label only (e.g. "ns1").
func (s *DomainsService) UpdateGlue(ctx context.Context, domain, host string, ips []string) error {
	return s.client.do(ctx, "/domain/updateGlue/"+seg(domain)+"/"+seg(host), map[string]any{"ips": ips}, nil)
}

// DeleteGlue removes the glue record for host. host is the subdomain label only
// (e.g. "ns1").
func (s *DomainsService) DeleteGlue(ctx context.Context, domain, host string) error {
	return s.client.do(ctx, "/domain/deleteGlue/"+seg(domain)+"/"+seg(host), nil, nil)
}
