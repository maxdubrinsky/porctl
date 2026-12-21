package porkbun

import "context"

type AftermarketService struct {
	client *Client
}

func newAftermarketService(c *Client) *AftermarketService {
	return &AftermarketService{client: c}
}

type AftermarketListing struct {
	Domain       string   `json:"domain"`
	TLD          string   `json:"tld"`
	Price        FlexInt  `json:"price"`
	PriceDisplay string   `json:"priceDisplay"`
	PriceMeaning string   `json:"priceMeaning"`
	SaleType     string   `json:"saleType"`
	Source       string   `json:"source"`
	FastTransfer FlexBool `json:"fastTransfer"`
	BuyURL       string   `json:"buyUrl"`
}

type AftermarketSearchOptions struct {
	Query    string
	TLD      string
	SaleType string
	PriceMin int
	PriceMax int
	Limit    int
}

type AftermarketSearchResult struct {
	Query              string               `json:"query"`
	ExactMatch         *AftermarketListing  `json:"exactMatch"`
	Listings           []AftermarketListing `json:"listings"`
	Count              int                  `json:"count"`
	Total              int                  `json:"total"`
	SourcesUnavailable []string             `json:"sourcesUnavailable,omitempty"`
	Note               string               `json:"note,omitempty"`
}

func (s *AftermarketService) Search(ctx context.Context, opts AftermarketSearchOptions) (*AftermarketSearchResult, error) {
	body := map[string]any{"query": opts.Query}
	if opts.TLD != "" {
		body["tld"] = opts.TLD
	}
	if opts.SaleType != "" {
		body["saleType"] = opts.SaleType
	}
	if opts.PriceMin > 0 {
		body["priceMin"] = opts.PriceMin
	}
	if opts.PriceMax > 0 {
		body["priceMax"] = opts.PriceMax
	}
	if opts.Limit > 0 {
		body["limit"] = opts.Limit
	}
	var r struct {
		apiStatus
		Query              string               `json:"query"`
		ExactMatch         *AftermarketListing  `json:"exactMatch"`
		Listings           []AftermarketListing `json:"listings"`
		Count              FlexInt              `json:"count"`
		Total              FlexInt              `json:"total"`
		SourcesUnavailable []string             `json:"sourcesUnavailable"`
		Note               string               `json:"note"`
	}
	if err := s.client.do(ctx, "/aftermarket/search", body, &r); err != nil {
		return nil, err
	}
	listings := r.Listings
	if listings == nil {
		listings = []AftermarketListing{}
	}
	return &AftermarketSearchResult{
		Query:              r.Query,
		ExactMatch:         r.ExactMatch,
		Listings:           listings,
		Count:              r.Count.Int(),
		Total:              r.Total.Int(),
		SourcesUnavailable: r.SourcesUnavailable,
		Note:               r.Note,
	}, nil
}
