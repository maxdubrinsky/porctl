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

type rawCheckResponse struct {
	Avail             string         `json:"avail"`
	Type              string         `json:"type"`
	Price             string         `json:"price"`
	RegularPrice      string         `json:"regularPrice"`
	FirstYearPromo    string         `json:"firstYearPromo"`
	Premium           string         `json:"premium"`
	MinDuration       FlexInt        `json:"minDuration"`
	IDNLanguages      []IDNLanguage  `json:"idnLanguages"`
	InYourAccount     bool           `json:"inYourAccount"`
	AftermarketSearch string         `json:"aftermarketSearch"`
	Note              string         `json:"note"`
	Additional        map[string]any `json:"additional"`
}

func (r rawCheckResponse) result() CheckResult {
	return CheckResult{
		Available:         strings.EqualFold(r.Avail, "yes"),
		Type:              r.Type,
		Price:             r.Price,
		RegularPrice:      r.RegularPrice,
		FirstYearPromo:    r.FirstYearPromo,
		Premium:           strings.EqualFold(r.Premium, "yes"),
		MinDuration:       r.MinDuration.Int(),
		IDNLanguages:      r.IDNLanguages,
		InYourAccount:     r.InYourAccount,
		AftermarketSearch: r.AftermarketSearch,
		Note:              r.Note,
		Additional:        r.Additional,
	}
}

// Check reports whether a domain is available to register, with current pricing.
//
// This endpoint is rate-limited (typically 1 request per 10s per account).
func (s *DomainsService) Check(ctx context.Context, domain string) (*CheckResult, error) {
	var r struct {
		apiStatus
		Response rawCheckResponse `json:"response"`
	}
	if err := s.client.do(ctx, "/domain/checkDomain/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	res := r.Response.result()
	return &res, nil
}

type BulkCheckResult struct {
	Checked    int                    `json:"checked"`
	Domains    map[string]CheckResult `json:"domains"`
	Unresolved []string               `json:"unresolved,omitempty"`
	Invalid    []map[string]any       `json:"invalid,omitempty"`
	Limits     map[string]any         `json:"limits,omitempty"`
}

func (s *DomainsService) CheckBulk(ctx context.Context, domains []string) (*BulkCheckResult, error) {
	var r struct {
		apiStatus
		Checked    FlexInt                     `json:"checked"`
		Domains    map[string]rawCheckResponse `json:"domains"`
		Unresolved []string                    `json:"unresolved"`
		Invalid    []map[string]any            `json:"invalid"`
		Limits     map[string]any              `json:"limits"`
	}
	if err := s.client.do(ctx, "/domain/checkDomain", map[string]any{"domains": domains}, &r); err != nil {
		return nil, err
	}
	out := &BulkCheckResult{
		Checked:    r.Checked.Int(),
		Domains:    make(map[string]CheckResult, len(r.Domains)),
		Unresolved: r.Unresolved,
		Invalid:    r.Invalid,
		Limits:     r.Limits,
	}
	for name, res := range r.Domains {
		out.Domains[name] = res.result()
	}
	return out, nil
}

type DomainContact struct {
	FirstName        string `json:"firstName"`
	LastName         string `json:"lastName,omitempty"`
	Organization     string `json:"organization,omitempty"`
	Address1         string `json:"address1"`
	Address2         string `json:"address2,omitempty"`
	Address3         string `json:"address3,omitempty"`
	City             string `json:"city"`
	State            string `json:"state,omitempty"`
	PostalCode       string `json:"postalCode"`
	Country          string `json:"country"`
	Phone            string `json:"phone"`
	PhoneCountryCode string `json:"phoneCountryCode"`
	Fax              string `json:"fax,omitempty"`
	Email            string `json:"email"`
}

type DomainContacts struct {
	Registrant *DomainContact `json:"registrant,omitempty"`
	Admin      *DomainContact `json:"admin,omitempty"`
	Tech       *DomainContact `json:"tech,omitempty"`
	Billing    *DomainContact `json:"billing,omitempty"`
}

func (s *DomainsService) GetContacts(ctx context.Context, domain string) (*DomainContacts, error) {
	var r struct {
		apiStatus
		Contacts *DomainContacts `json:"contacts"`
	}
	if err := s.client.doGet(ctx, "/domain/getContacts/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	if r.Contacts == nil {
		return &DomainContacts{}, nil
	}
	return r.Contacts, nil
}

type UpdateContactsInput struct {
	Contacts                *DomainContacts `json:"contacts,omitempty"`
	Contact                 *DomainContact  `json:"contact,omitempty"`
	DryRun                  bool            `json:"dryRun,omitempty"`
	AddressValidationChoice string          `json:"addressValidationChoice,omitempty"`
}

type UpdateContactsResult struct {
	apiStatus
	RegistrantChanged FlexBool  `json:"registrantChanged"`
	DryRun            FlexBool  `json:"dryRun,omitempty"`
	WouldSucceed      *FlexBool `json:"wouldSucceed,omitempty"`
}

func (s *DomainsService) UpdateContacts(ctx context.Context, domain string, in UpdateContactsInput) (*UpdateContactsResult, error) {
	var r UpdateContactsResult
	if err := s.client.do(ctx, "/domain/updateContacts/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type RegistrationRequirements struct {
	TLD                       string         `json:"tld"`
	APIRegisterable           FlexBool       `json:"apiRegisterable"`
	RegistrationDurationYears FlexInt        `json:"registrationDurationYears"`
	MaxRegistrationYears      *FlexInt       `json:"maxRegistrationYears,omitempty"`
	WhoisPrivacySupported     FlexBool       `json:"whoisPrivacySupported"`
	RequiresValidatedAddress  FlexBool       `json:"requiresValidatedAddress"`
	RegistrantOnly            FlexBool       `json:"registrantOnly"`
	RequestSchema             map[string]any `json:"requestSchema,omitempty"`
	RegistryRequirements      map[string]any `json:"registryRequirements,omitempty"`
	NotAPIRegisterableReason  string         `json:"notApiRegisterableReason,omitempty"`
}

func (s *DomainsService) GetRegistrationRequirements(ctx context.Context, tld string) (*RegistrationRequirements, error) {
	var r RegistrationRequirements
	if err := s.client.doGet(ctx, "/domain/getRegistrationRequirements/"+seg(tld), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type TransferSetupResult struct {
	Domain             string         `json:"domain"`
	Transfer           map[string]any `json:"transfer,omitempty"`
	Held               FlexInt        `json:"held"`
	ZoneReady          FlexInt        `json:"zoneReady"`
	RecordCount        FlexInt        `json:"recordCount"`
	Delegation         map[string]any `json:"delegation,omitempty"`
	DNSSEC             FlexInt        `json:"dnssec"`
	NextStep           map[string]any `json:"nextStep,omitempty"`
	PorkbunNameservers []string       `json:"porkbunNameservers,omitempty"`
}

func (s *DomainsService) GetTransferSetup(ctx context.Context, domain string) (*TransferSetupResult, error) {
	var r TransferSetupResult
	if err := s.client.doGet(ctx, "/domain/getTransferSetup/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type TransferPrepareOptions struct {
	DryRun bool
}

type TransferPrepareResult struct {
	apiStatus
	Domain             string    `json:"domain,omitempty"`
	ZoneReady          FlexBool  `json:"zoneReady"`
	RecordCount        FlexInt   `json:"recordCount"`
	PorkbunNameservers []string  `json:"porkbunNameservers,omitempty"`
	DryRun             FlexBool  `json:"dryRun,omitempty"`
	WouldSucceed       *FlexBool `json:"wouldSucceed,omitempty"`
}

func (s *DomainsService) PrepareTransfer(ctx context.Context, domain string, opts TransferPrepareOptions) (*TransferPrepareResult, error) {
	body := map[string]any{}
	if opts.DryRun {
		body["dryRun"] = true
	}
	var r TransferPrepareResult
	if err := s.client.do(ctx, "/domain/prepareTransfer/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type TransferStartOptions struct {
	Force  bool
	DryRun bool
}

type TransferStartResult struct {
	apiStatus
	Domain       string    `json:"domain,omitempty"`
	DryRun       FlexBool  `json:"dryRun,omitempty"`
	WouldSucceed *FlexBool `json:"wouldSucceed,omitempty"`
}

func (s *DomainsService) StartTransfer(ctx context.Context, domain string, opts TransferStartOptions) (*TransferStartResult, error) {
	body := map[string]any{}
	if opts.Force {
		body["force"] = true
	}
	if opts.DryRun {
		body["dryRun"] = true
	}
	var r TransferStartResult
	if err := s.client.do(ctx, "/domain/startTransfer/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type TransferCancelOptions struct {
	DryRun bool
}

type TransferCancelResult struct {
	apiStatus
	Domain              string    `json:"domain,omitempty"`
	Cancelled           FlexBool  `json:"cancelled"`
	PreviousStatus      string    `json:"previousStatus,omitempty"`
	TransferStatus      string    `json:"transferStatus,omitempty"`
	WithdrawnAtRegistry FlexBool  `json:"withdrawnAtRegistry"`
	RegistryResultCode  string    `json:"registryResultCode,omitempty"`
	RegistryCode        string    `json:"registryCode,omitempty"`
	Refunded            FlexBool  `json:"refunded"`
	RefundAmount        FlexInt   `json:"refundAmount,omitempty"`
	OrderID             FlexInt   `json:"orderId,omitempty"`
	DryRun              FlexBool  `json:"dryRun,omitempty"`
	WouldSucceed        *FlexBool `json:"wouldSucceed,omitempty"`
}

func (s *DomainsService) CancelTransfer(ctx context.Context, domain string, opts TransferCancelOptions) (*TransferCancelResult, error) {
	body := map[string]any{}
	if opts.DryRun {
		body["dryRun"] = true
	}
	var r TransferCancelResult
	if err := s.client.do(ctx, "/domain/cancelTransfer/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type TransferAuthCodeOptions struct {
	DryRun bool
}

type TransferAuthCodeResult struct {
	apiStatus
	Domain         string    `json:"domain,omitempty"`
	AuthCodeValid  FlexBool  `json:"authCodeValid"`
	PreviousStatus string    `json:"previousStatus,omitempty"`
	TransferStatus string    `json:"transferStatus,omitempty"`
	DryRun         FlexBool  `json:"dryRun,omitempty"`
	WouldSucceed   *FlexBool `json:"wouldSucceed,omitempty"`
}

func (s *DomainsService) UpdateTransferAuthCode(ctx context.Context, domain, authCode string, opts TransferAuthCodeOptions) (*TransferAuthCodeResult, error) {
	body := map[string]any{"authCode": authCode}
	if opts.DryRun {
		body["dryRun"] = true
	}
	var r TransferAuthCodeResult
	if err := s.client.do(ctx, "/domain/updateTransferAuthCode/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
