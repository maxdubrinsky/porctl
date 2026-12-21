package porkbun

import "context"

// URLForward is a domain-level URL forward as returned by
// [DomainsService.GetURLForwarding].
//
// Subdomain is the subdomain portion only — empty for the root domain. Type is
// "permanent" (HTTP 301) or "temporary". IncludePath and Wildcard come back as
// "yes"/"no" strings and are decoded into bools.
type URLForward struct {
	ID           string   `json:"id"`
	Subdomain    string   `json:"subdomain"`
	Location     string   `json:"location"`
	Type         string   `json:"type"`
	RedirectType string   `json:"redirectType,omitempty"`
	IncludePath  FlexBool `json:"includePath"`
	Wildcard     FlexBool `json:"wildcard"`
}

// URLForwardInput is the payload for [DomainsService.AddURLForward].
//
// Subdomain is the subdomain portion only — leave it empty to forward the root
// domain. Type must be "temporary" or "permanent". IncludePath appends the
// request URI path to the destination; Wildcard also forwards subdomains of the
// forwarded subdomain.
type URLForwardInput struct {
	Subdomain    string
	Location     string
	Type         string
	RedirectType string
	IncludePath  bool
	Wildcard     bool
}

// GetURLForwarding returns all active URL forwards for the domain.
func (s *DomainsService) GetURLForwarding(ctx context.Context, domain string) ([]URLForward, error) {
	var r struct {
		apiStatus
		Forwards []URLForward `json:"forwards"`
	}
	if err := s.client.do(ctx, "/domain/getUrlForwarding/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return r.Forwards, nil
}

// AddURLForward creates a URL forward for the domain (or a subdomain of it).
func (s *DomainsService) AddURLForward(ctx context.Context, domain string, in URLForwardInput) ([]string, error) {
	body := map[string]any{
		"subdomain":   in.Subdomain,
		"location":    in.Location,
		"type":        in.Type,
		"includePath": yesNo(in.IncludePath),
		"wildcard":    yesNo(in.Wildcard),
	}
	if in.RedirectType != "" {
		body["redirectType"] = in.RedirectType
	}
	var r apiStatus
	if err := s.client.do(ctx, "/domain/addUrlForward/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return r.Warnings, nil
}

// DeleteURLForward removes a URL forward by its numeric ID.
func (s *DomainsService) DeleteURLForward(ctx context.Context, domain, id string) ([]string, error) {
	var r apiStatus
	if err := s.client.do(ctx, "/domain/deleteUrlForward/"+seg(domain)+"/"+seg(id), nil, &r); err != nil {
		return nil, err
	}
	return r.Warnings, nil
}

// yesNo renders a bool as the API's "yes"/"no" string.
func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
