package porkbun

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"testing"
)

func TestAftermarketSearch(t *testing.T) {
	var got url.Values
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/aftermarket/search" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = r.URL.Query()
		io.WriteString(w, `{"status":"SUCCESS","query":"coffee.com","exactMatch":{"domain":"coffee.com","tld":"com","price":4988800,"priceDisplay":"$49,888.00","priceMeaning":"buy_now_price","saleType":"buy_now","source":"sedo","fastTransfer":true,"buyUrl":"https://porkbun.com/checkout/search?q=coffee.com"},"listings":[{"domain":"coffee.com","tld":"com","price":4988800,"priceDisplay":"$49,888.00","priceMeaning":"buy_now_price","saleType":"buy_now","source":"sedo","fastTransfer":true,"buyUrl":"https://porkbun.com/checkout/search?q=coffee.com"},{"domain":"coffee.net","tld":"net","price":"1234","priceDisplay":"$12.34","priceMeaning":"current_bid","saleType":"auction","source":"dax","fastTransfer":false,"buyUrl":"https://porkbun.com/checkout/search?q=coffee.net"}],"count":2,"total":10,"sourcesUnavailable":["partners"],"note":"cached"}`)
	})

	res, err := c.Aftermarket.Search(context.Background(), AftermarketSearchOptions{
		Query:    "coffee.com",
		TLD:      "com",
		SaleType: "buy_now",
		PriceMin: 1000,
		PriceMax: 5000000,
		Limit:    25,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("query") != "coffee.com" || got.Get("tld") != "com" || got.Get("saleType") != "buy_now" {
		t.Errorf("query = %v", got)
	}
	if got.Get("priceMin") != "1000" || got.Get("priceMax") != "5000000" || got.Get("limit") != "25" {
		t.Errorf("numeric filters = %v", got)
	}
	if res.Query != "coffee.com" || res.ExactMatch == nil {
		t.Fatalf("result = %+v", res)
	}
	if res.ExactMatch.Domain != "coffee.com" || res.ExactMatch.Price.Int() != 4988800 || res.ExactMatch.PriceMeaning != "buy_now_price" || res.ExactMatch.SaleType != "buy_now" || res.ExactMatch.Source != "sedo" || !res.ExactMatch.FastTransfer.Bool() || res.ExactMatch.BuyURL == "" {
		t.Errorf("exactMatch = %+v", res.ExactMatch)
	}
	if len(res.Listings) != 2 || res.Listings[0].Domain != "coffee.com" || res.Listings[1].Domain != "coffee.net" {
		t.Fatalf("listings = %+v", res.Listings)
	}
	if res.Listings[1].Price.Int() != 1234 || res.Listings[1].SaleType != "auction" || res.Listings[1].FastTransfer.Bool() {
		t.Errorf("listing[1] = %+v", res.Listings[1])
	}
	if res.Count != 2 || res.Total != 10 || len(res.SourcesUnavailable) != 1 || res.SourcesUnavailable[0] != "partners" || res.Note != "cached" {
		t.Errorf("result metadata = %+v", res)
	}

	_, err = c.Aftermarket.Search(context.Background(), AftermarketSearchOptions{Query: "coffee"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("query") != "coffee" {
		t.Errorf("query = %v", got.Get("query"))
	}
	for _, key := range []string{"tld", "saleType", "priceMin", "priceMax", "limit"} {
		if got.Has(key) {
			t.Errorf("%s should be omitted when unset: %v", key, got)
		}
	}
}
