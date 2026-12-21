package porkbun

import (
	"context"
	"sort"
)

// DNSSECRecord is a registry-level DNSSEC record as returned by
// [DNSService.GetDNSSEC]. The API keys these records by their KeyTag value;
// the same value is repeated in the KeyTag field. PubKey is populated only for
// key-data records.
type DNSSECRecord struct {
	KeyTag     string `json:"keyTag"`
	Algorithm  string `json:"alg"`
	DigestType string `json:"digestType"`
	Digest     string `json:"digest"`
	PubKey     string `json:"pubKey,omitempty"`
}

// DNSSECInput is the payload for [DNSService.CreateDNSSEC]. KeyTag, Algorithm,
// DigestType, and Digest are the minimum required by every registry and form
// the DS record; the remaining KeyData fields and MaxSigLife are optional and
// registry-specific, omitted if the registry does not accept them. Every field
// is a string, matching the API.
type DNSSECInput struct {
	KeyTag     string `json:"keyTag"`
	Algorithm  string `json:"alg"`
	DigestType string `json:"digestType"`
	Digest     string `json:"digest"`

	MaxSigLife      string `json:"maxSigLife,omitempty"`
	KeyDataFlags    string `json:"keyDataFlags,omitempty"`
	KeyDataProtocol string `json:"keyDataProtocol,omitempty"`
	KeyDataAlgo     string `json:"keyDataAlgo,omitempty"`
	KeyDataPubKey   string `json:"keyDataPubKey,omitempty"`
}

// GetDNSSEC returns the registry DNSSEC records for the domain.
//
// The API returns the records as an object keyed by key tag; this method
// flattens that map into a slice sorted by KeyTag for stable display. Use
// [DNSService.GetDNSSECMap] if you need the raw keyed form.
func (s *DNSService) GetDNSSEC(ctx context.Context, domain string) ([]DNSSECRecord, error) {
	m, err := s.GetDNSSECMap(ctx, domain)
	if err != nil {
		return nil, err
	}
	recs := make([]DNSSECRecord, 0, len(m))
	for _, r := range m {
		recs = append(recs, r)
	}
	sort.Slice(recs, func(i, j int) bool { return recs[i].KeyTag < recs[j].KeyTag })
	return recs, nil
}

// GetDNSSECMap returns the registry DNSSEC records for the domain keyed by key
// tag, exactly as the API reports them.
func (s *DNSService) GetDNSSECMap(ctx context.Context, domain string) (map[string]DNSSECRecord, error) {
	var r struct {
		apiStatus
		Records map[string]DNSSECRecord `json:"records"`
	}
	if err := s.client.do(ctx, "/dns/getDnssecRecords/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return r.Records, nil
}

// CreateDNSSEC creates a registry DNSSEC DS (or key-data) record for the domain.
func (s *DNSService) CreateDNSSEC(ctx context.Context, domain string, in DNSSECInput) ([]string, error) {
	var r apiStatus
	if err := s.client.do(ctx, "/dns/createDnssecRecord/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return r.Warnings, nil
}

// DeleteDNSSEC removes the registry DNSSEC record identified by key tag. Note
// that most registries delete every record matching the key data, not only the
// record with the given key tag.
func (s *DNSService) DeleteDNSSEC(ctx context.Context, domain, keyTag string) error {
	return s.client.do(ctx, "/dns/deleteDnssecRecord/"+seg(domain)+"/"+seg(keyTag), nil, nil)
}
