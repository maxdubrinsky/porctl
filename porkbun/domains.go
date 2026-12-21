package porkbun

import (
	"context"
	"strconv"
	"strings"
)

// pageSize is the maximum number of domains the API returns per listAll page.
const pageSize = 1000

// DomainsService covers domain inventory, availability, and nameservers.
//
// The credit-spending lifecycle operations (registration, renewal, transfer)
// live alongside these but are intentionally not yet wired into the CLI/MCP
// surface; see lifecycle.go.
type DomainsService struct {
	client *Client
}

// Domain is an entry returned by [DomainsService.ListAll].
type Domain struct {
	Domain       string   `json:"domain"`
	Status       string   `json:"status"`
	TLD          string   `json:"tld"`
	CreateDate   string   `json:"createDate"`
	AddedDate    string   `json:"addedDate,omitempty"`
	ExpireDate   string   `json:"expireDate"`
	SecurityLock FlexBool `json:"securityLock"`
	WhoisPrivacy FlexBool `json:"whoisPrivacy"`
	AutoRenew    FlexBool `json:"autoRenew"`
	APIAccess    FlexBool `json:"apiAccess"`
	NotLocal     FlexBool `json:"notLocal"`
	Labels       []Label  `json:"labels,omitempty"`
}

// Label is a user-applied domain label. Labels are read-only via the API.
type Label struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Color string `json:"color"`
}

// ListAllOptions controls a single page of [DomainsService.ListAll].
type ListAllOptions struct {
	// Start is the zero-based offset into the account's domains.
	Start int
	// IncludeLabels adds label metadata to each returned domain.
	IncludeLabels      bool
	Domain             string
	NameContains       string
	ExpiringWithinDays int
	AddedAfter         string
	AddedBefore        string
	CreatedAfter       string
	CreatedBefore      string
	ExpiresAfter       string
	ExpiresBefore      string
	TLDs               []string
	AutoRenew          string
	APIAccess          string
	SortName           string
	SortDirection      string
}

// ListAll returns one page (up to 1000) of the account's domains. For the full
// inventory use [DomainsService.ListAllPaged].
func (s *DomainsService) ListAll(ctx context.Context, opts *ListAllOptions) ([]Domain, error) {
	body := map[string]any{}
	if opts != nil {
		if opts.Start > 0 {
			body["start"] = strconv.Itoa(opts.Start)
		}
		if opts.IncludeLabels {
			body["includeLabels"] = "yes"
		}
		if opts.Domain != "" {
			body["domain"] = opts.Domain
		}
		if opts.NameContains != "" {
			body["nameContains"] = opts.NameContains
		}
		if opts.ExpiringWithinDays > 0 {
			body["expiringWithinDays"] = opts.ExpiringWithinDays
		}
		for key, val := range map[string]string{
			"addedAfter":    opts.AddedAfter,
			"addedBefore":   opts.AddedBefore,
			"createdAfter":  opts.CreatedAfter,
			"createdBefore": opts.CreatedBefore,
			"expiresAfter":  opts.ExpiresAfter,
			"expiresBefore": opts.ExpiresBefore,
			"autoRenew":     opts.AutoRenew,
			"apiAccess":     opts.APIAccess,
			"sortName":      opts.SortName,
			"sortDirection": opts.SortDirection,
		} {
			if val != "" {
				body[key] = val
			}
		}
		if len(opts.TLDs) > 0 {
			body["tlds"] = opts.TLDs
		}
	}
	var r struct {
		apiStatus
		Domains []Domain `json:"domains"`
	}
	if err := s.client.do(ctx, "/domain/listAll", body, &r); err != nil {
		return nil, err
	}
	return r.Domains, nil
}

// ListAllPaged returns every domain in the account, following pagination.
func (s *DomainsService) ListAllPaged(ctx context.Context, includeLabels bool) ([]Domain, error) {
	var all []Domain
	for start := 0; ; start += pageSize {
		page, err := s.ListAll(ctx, &ListAllOptions{Start: start, IncludeLabels: includeLabels})
		if err != nil {
			return all, err
		}
		all = append(all, page...)
		if len(page) < pageSize {
			return all, nil
		}
	}
}

// GetNameservers returns the authoritative nameservers for the domain.
func (s *DomainsService) GetNameservers(ctx context.Context, domain string) ([]string, error) {
	var r struct {
		apiStatus
		NS []string `json:"ns"`
	}
	if err := s.client.do(ctx, "/domain/getNs/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return r.NS, nil
}

// UpdateNameservers replaces the domain's nameservers with the ordered list.
func (s *DomainsService) UpdateNameservers(ctx context.Context, domain string, ns []string) ([]string, error) {
	var r apiStatus
	if err := s.client.do(ctx, "/domain/updateNs/"+seg(domain), map[string]any{"ns": ns}, &r); err != nil {
		return nil, err
	}
	return r.Warnings, nil
}

// CheckResult reports a domain's availability and pricing.
type CheckResult struct {
	Available         bool           `json:"available"`
	Type              string         `json:"type"`
	Price             string         `json:"price"`
	RegularPrice      string         `json:"regularPrice"`
	FirstYearPromo    string         `json:"firstYearPromo"`
	Premium           bool           `json:"premium"`
	MinDuration       int            `json:"minDuration,omitempty"`
	IDNLanguages      []IDNLanguage  `json:"idnLanguages,omitempty"`
	InYourAccount     bool           `json:"inYourAccount,omitempty"`
	AftermarketSearch string         `json:"aftermarketSearch,omitempty"`
	Note              string         `json:"note,omitempty"`
	Additional        map[string]any `json:"additional,omitempty"`
}

type IDNLanguage struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

// Check reports whether a domain is available to register, with current pricing.
//
// This endpoint is rate-limited (typically 1 request per 10s per account).
func (s *DomainsService) Check(ctx context.Context, domain string) (*CheckResult, error) {
	var r struct {
		apiStatus
		Response struct {
			Avail             string         `json:"avail"`
			Type              string         `json:"type"`
			Price             string         `json:"price"`
			RegularPrice      string         `json:"regularPrice"`
			FirstYearPromo    string         `json:"firstYearPromo"`
			Premium           string         `json:"premium"`
			MinDuration       int            `json:"minDuration"`
			IDNLanguages      []IDNLanguage  `json:"idnLanguages"`
			InYourAccount     bool           `json:"inYourAccount"`
			AftermarketSearch string         `json:"aftermarketSearch"`
			Note              string         `json:"note"`
			Additional        map[string]any `json:"additional"`
		} `json:"response"`
	}
	if err := s.client.do(ctx, "/domain/checkDomain/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &CheckResult{
		Available:         strings.EqualFold(r.Response.Avail, "yes"),
		Type:              r.Response.Type,
		Price:             r.Response.Price,
		RegularPrice:      r.Response.RegularPrice,
		FirstYearPromo:    r.Response.FirstYearPromo,
		Premium:           strings.EqualFold(r.Response.Premium, "yes"),
		MinDuration:       r.Response.MinDuration,
		IDNLanguages:      r.Response.IDNLanguages,
		InYourAccount:     r.Response.InYourAccount,
		AftermarketSearch: r.Response.AftermarketSearch,
		Note:              r.Response.Note,
		Additional:        r.Response.Additional,
	}, nil
}
