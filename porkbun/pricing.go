package porkbun

import (
	"bytes"
	"context"
	"encoding/json"
)

// PricingService accesses Porkbun's public default pricing.
type PricingService struct {
	client *Client
}

// TLDPricing is the default registration/renewal/transfer pricing for a single
// TLD. Prices are USD strings (e.g. "11.08").
type TLDPricing struct {
	Registration string  `json:"registration"`
	Renewal      string  `json:"renewal"`
	Transfer     string  `json:"transfer"`
	SpecialType  string  `json:"specialType,omitempty"`
	Coupons      Coupons `json:"coupons,omitempty"`
}

// Coupon describes an available pricing coupon.
type Coupon struct {
	Code          string   `json:"code"`
	MaxPerUser    FlexInt  `json:"max_per_user"`
	FirstYearOnly FlexBool `json:"first_year_only"`
	Type          string   `json:"type"`
	Amount        string   `json:"amount"`
}

// Coupons tolerates Porkbun returning either an object keyed by product type
// or an empty array (when there are no coupons).
type Coupons map[string]Coupon

func (c *Coupons) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || b[0] == '[' || bytes.Equal(b, []byte("null")) {
		*c = nil
		return nil
	}
	m := map[string]Coupon{}
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	*c = m
	return nil
}

// Get returns default pricing keyed by TLD. Pass one or more TLDs (without a
// leading dot) to filter; pass none for every supported TLD. No credentials
// are required.
func (s *PricingService) Get(ctx context.Context, tlds ...string) (map[string]TLDPricing, []string, error) {
	var body any
	if len(tlds) > 0 {
		body = map[string]any{"tlds": tlds}
	}
	var r struct {
		apiStatus
		Pricing     map[string]TLDPricing `json:"pricing"`
		Unsupported []string              `json:"unsupported"`
	}
	if err := s.client.do(ctx, "/pricing/get", body, &r); err != nil {
		return nil, nil, err
	}
	return r.Pricing, r.Unsupported, nil
}
