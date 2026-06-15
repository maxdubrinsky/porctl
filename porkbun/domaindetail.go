package porkbun

import "context"

// DomainDetail is the full metadata for a single domain returned by
// [DomainsService.Get]. It mirrors a [Domain] from listAll and adds the
// per-domain API-access flag the single-domain endpoint reports.
type DomainDetail struct {
	Domain       string   `json:"domain"`
	Status       string   `json:"status"`
	TLD          string   `json:"tld"`
	CreateDate   string   `json:"createDate"`
	ExpireDate   string   `json:"expireDate"`
	SecurityLock FlexBool `json:"securityLock"`
	WhoisPrivacy FlexBool `json:"whoisPrivacy"`
	AutoRenew    FlexBool `json:"autoRenew"`
	APIAccess    FlexBool `json:"apiAccess"`
	NotLocal     FlexBool `json:"notLocal"`
	Labels       []Label  `json:"labels,omitempty"`
}

// Get returns the metadata for a single domain in the account. The API reports
// HTTP 404 / DOMAIN_NOT_FOUND (surfaced as an error) when the domain is not in
// the account.
func (s *DomainsService) Get(ctx context.Context, domain string) (*DomainDetail, error) {
	var r struct {
		apiStatus
		Domain DomainDetail `json:"domain"`
	}
	if err := s.client.do(ctx, "/domain/get/"+seg(domain), map[string]any{"includeLabels": "yes"}, &r); err != nil {
		return nil, err
	}
	return &r.Domain, nil
}

// SetAutoRenew turns auto-renew on or off for the domain, translating the bool
// to the API's "on"/"off" status value.
func (s *DomainsService) SetAutoRenew(ctx context.Context, domain string, enabled bool) error {
	status := "off"
	if enabled {
		status = "on"
	}
	return s.client.do(ctx, "/domain/updateAutoRenew/"+seg(domain), map[string]any{"status": status}, nil)
}
