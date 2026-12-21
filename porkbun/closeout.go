package porkbun

import (
	"context"
	"net/url"
	"strconv"
)

type CloseoutService struct {
	client *Client
}

func newCloseoutService(c *Client) *CloseoutService {
	return &CloseoutService{client: c}
}

type Closeout struct {
	CloseoutID           int     `json:"closeoutId"`
	Domain               string  `json:"domain"`
	TLD                  string  `json:"tld"`
	Price                int     `json:"price"`
	ProviderRenewalPrice *int    `json:"providerRenewalPrice"`
	RenewalPrice         *int    `json:"renewalPrice"`
	TotalPrice           *int    `json:"totalPrice"`
	LocalDomain          *bool   `json:"localDomain"`
	Age                  *int    `json:"age"`
	RegistrationDate     *string `json:"registrationDate"`
	EndTime              *string `json:"endTime"`
	NameLength           *int    `json:"nameLength"`
	IsIDN                bool    `json:"isIdn"`
	EstibotAppraisal     *int    `json:"estibotAppraisal"`
	MonthlyVisitors      *int    `json:"monthlyVisitors"`
	InboundLinks         *int    `json:"inboundLinks"`
	ExpiredRevenue       *int    `json:"expiredRevenue"`
	OtherTLDCount        *int    `json:"otherTldCount"`
}

type CloseoutSearchInput struct {
	Query         string `json:"query,omitempty"`
	TLD           string `json:"tld,omitempty"`
	NameLength    *int   `json:"nameLength,omitempty"`
	AgeMin        *int   `json:"ageMin,omitempty"`
	AgeMax        *int   `json:"ageMax,omitempty"`
	PriceMin      *int   `json:"priceMin,omitempty"`
	PriceMax      *int   `json:"priceMax,omitempty"`
	SortName      string `json:"sortName,omitempty"`
	SortDirection string `json:"sortDirection,omitempty"`
	Start         *int   `json:"start,omitempty"`
	Limit         *int   `json:"limit,omitempty"`
}

type CloseoutSearchResult struct {
	apiStatus
	Count          int        `json:"count"`
	TotalAvailable int        `json:"totalAvailable"`
	Start          int        `json:"start"`
	Limit          int        `json:"limit"`
	Closeouts      []Closeout `json:"closeouts"`
}

func (s *CloseoutService) Search(ctx context.Context, in CloseoutSearchInput) (*CloseoutSearchResult, error) {
	q := url.Values{}
	if in.Query != "" {
		q.Set("query", in.Query)
	}
	if in.TLD != "" {
		q.Set("tld", in.TLD)
	}
	if in.NameLength != nil {
		q.Set("nameLength", strconv.Itoa(*in.NameLength))
	}
	if in.AgeMin != nil {
		q.Set("ageMin", strconv.Itoa(*in.AgeMin))
	}
	if in.AgeMax != nil {
		q.Set("ageMax", strconv.Itoa(*in.AgeMax))
	}
	if in.PriceMin != nil {
		q.Set("priceMin", strconv.Itoa(*in.PriceMin))
	}
	if in.PriceMax != nil {
		q.Set("priceMax", strconv.Itoa(*in.PriceMax))
	}
	if in.SortName != "" {
		q.Set("sortName", in.SortName)
	}
	if in.SortDirection != "" {
		q.Set("sortDirection", in.SortDirection)
	}
	if in.Start != nil {
		q.Set("start", strconv.Itoa(*in.Start))
	}
	if in.Limit != nil {
		q.Set("limit", strconv.Itoa(*in.Limit))
	}
	var r CloseoutSearchResult
	if err := s.client.doGet(ctx, "/closeout/search", q, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type CloseoutGetResult struct {
	apiStatus
	Available bool     `json:"available"`
	Closeout  Closeout `json:"closeout"`
}

func (s *CloseoutService) Get(ctx context.Context, domain string) (*CloseoutGetResult, error) {
	var r CloseoutGetResult
	if err := s.client.doGet(ctx, "/closeout/get/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type CloseoutBuyInput struct {
	Cost           int    `json:"cost"`
	PayWith        string `json:"payWith,omitempty"`
	USDCCheckoutID string `json:"usdcCheckoutId,omitempty"`
	CardPaymentID  string `json:"cardPaymentId,omitempty"`
	DryRun         bool   `json:"dryRun,omitempty"`
}

type CloseoutBuyResult struct {
	apiStatus
	Domain        string `json:"domain"`
	OrderID       int    `json:"orderId"`
	CloseoutID    int    `json:"closeoutId"`
	CloseoutPrice int    `json:"closeoutPrice"`
	RenewalPrice  int    `json:"renewalPrice"`
	TotalPrice    int    `json:"totalPrice"`
}

func (s *CloseoutService) Buy(ctx context.Context, domain string, in CloseoutBuyInput) (*CloseoutBuyResult, error) {
	var r CloseoutBuyResult
	if err := s.client.do(ctx, "/closeout/buy/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
