package porkbun

import (
	"context"
	"io"
	"net/http"
	"testing"
)

func intPtr(v int) *int { return &v }

func TestCloseoutSearch(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/closeout/search" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("query") != "invest" || q.Get("tld") != "org" {
			t.Errorf("query/tld = %v / %v", q.Get("query"), q.Get("tld"))
		}
		if q.Get("nameLength") != "4" || q.Get("ageMin") != "10" || q.Get("ageMax") != "30" {
			t.Errorf("nameLength/age = %v / %v / %v", q.Get("nameLength"), q.Get("ageMin"), q.Get("ageMax"))
		}
		if q.Get("priceMin") != "500" || q.Get("priceMax") != "3000" {
			t.Errorf("price = %v / %v", q.Get("priceMin"), q.Get("priceMax"))
		}
		if q.Get("sortName") != "registrationDate" || q.Get("sortDirection") != "asc" {
			t.Errorf("sort = %v / %v", q.Get("sortName"), q.Get("sortDirection"))
		}
		if q.Get("start") != "20" || q.Get("limit") != "50" {
			t.Errorf("page = %v / %v", q.Get("start"), q.Get("limit"))
		}
		io.WriteString(w, `{"status":"SUCCESS","count":2,"totalAvailable":2,"start":20,"limit":50,
			"warnings":["ascending on revenue puts domains with no recorded figure first"],
			"closeouts":[
				{"closeoutId":101,"domain":"invest.org","tld":"org","price":899,"providerRenewalPrice":1099,"renewalPrice":null,"totalPrice":null,"localDomain":null,"age":12,"registrationDate":"2014-05-01T00:00:00Z","endTime":"2026-12-28T00:00:00Z","nameLength":4,"isIdn":false,"estibotAppraisal":250000,"monthlyVisitors":null,"inboundLinks":null,"expiredRevenue":null,"otherTldCount":3},
				{"closeoutId":102,"domain":"börse.org","tld":"org","price":1099,"providerRenewalPrice":null,"renewalPrice":null,"totalPrice":null,"localDomain":null,"age":null,"registrationDate":null,"endTime":null,"nameLength":null,"isIdn":true}
			]}`)
	})

	res, err := c.Closeout.Search(context.Background(), CloseoutSearchInput{
		Query:         "invest",
		TLD:           "org",
		NameLength:    intPtr(4),
		AgeMin:        intPtr(10),
		AgeMax:        intPtr(30),
		PriceMin:      intPtr(500),
		PriceMax:      intPtr(3000),
		SortName:      "registrationDate",
		SortDirection: "asc",
		Start:         intPtr(20),
		Limit:         intPtr(50),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 2 || res.TotalAvailable != 2 || res.Start != 20 || res.Limit != 50 {
		t.Errorf("paging = %+v", res)
	}
	if len(res.Warnings) != 1 {
		t.Errorf("warnings = %v", res.Warnings)
	}
	if len(res.Closeouts) != 2 {
		t.Fatalf("closeouts = %d, want 2", len(res.Closeouts))
	}
	first := res.Closeouts[0]
	if first.CloseoutID != 101 || first.Domain != "invest.org" || first.TLD != "org" || first.Price != 899 {
		t.Errorf("closeouts[0] = %+v", first)
	}
	if first.ProviderRenewalPrice == nil || *first.ProviderRenewalPrice != 1099 {
		t.Errorf("providerRenewalPrice = %v", first.ProviderRenewalPrice)
	}
	if first.RenewalPrice != nil || first.TotalPrice != nil || first.LocalDomain != nil {
		t.Errorf("get-only fields should be nil: %+v", first)
	}
	if first.Age == nil || *first.Age != 12 {
		t.Errorf("age = %v", first.Age)
	}
	if first.RegistrationDate == nil || *first.RegistrationDate != "2014-05-01T00:00:00Z" {
		t.Errorf("registrationDate = %v", first.RegistrationDate)
	}
	if first.EndTime == nil || *first.EndTime != "2026-12-28T00:00:00Z" {
		t.Errorf("endTime = %v", first.EndTime)
	}
	if first.IsIDN {
		t.Errorf("isIdn = true, want false")
	}
	if first.EstibotAppraisal == nil || *first.EstibotAppraisal != 250000 {
		t.Errorf("estibotAppraisal = %v", first.EstibotAppraisal)
	}
	if first.MonthlyVisitors != nil || first.InboundLinks != nil || first.ExpiredRevenue != nil {
		t.Errorf("nullable metrics should be nil: %+v", first)
	}
	if first.OtherTLDCount == nil || *first.OtherTLDCount != 3 {
		t.Errorf("otherTldCount = %v", first.OtherTLDCount)
	}

	second := res.Closeouts[1]
	if !second.IsIDN || second.Age != nil || second.RegistrationDate != nil || second.EndTime != nil {
		t.Errorf("closeouts[1] = %+v", second)
	}
}

func TestCloseoutSearchNoFilters(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/closeout/search" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		for _, k := range []string{"query", "tld", "nameLength", "ageMin", "ageMax", "priceMin", "priceMax", "sortName", "sortDirection", "start", "limit"} {
			if q.Has(k) {
				t.Errorf("%s should be omitted, got %v", k, q.Get(k))
			}
		}
		io.WriteString(w, `{"status":"SUCCESS","count":0,"totalAvailable":0,"start":0,"limit":100,"closeouts":[]}`)
	})

	res, err := c.Closeout.Search(context.Background(), CloseoutSearchInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Closeouts) != 0 || res.TotalAvailable != 0 {
		t.Errorf("result = %+v", res)
	}
}

func TestCloseoutGet(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/closeout/get/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","available":true,"closeout":{"closeoutId":101,"domain":"example.com","tld":"com","price":899,"providerRenewalPrice":1200,"renewalPrice":950,"totalPrice":1849,"localDomain":true,"age":12,"registrationDate":"2014-05-01T00:00:00Z","endTime":"2026-12-28T00:00:00Z","nameLength":7,"isIdn":false,"estibotAppraisal":250000,"monthlyVisitors":120,"inboundLinks":14,"expiredRevenue":300,"otherTldCount":3}}`)
	})

	res, err := c.Closeout.Get(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Available {
		t.Errorf("available = false, want true")
	}
	co := res.Closeout
	if co.CloseoutID != 101 || co.Domain != "example.com" || co.Price != 899 {
		t.Errorf("closeout = %+v", co)
	}
	if co.RenewalPrice == nil || *co.RenewalPrice != 950 {
		t.Errorf("renewalPrice = %v", co.RenewalPrice)
	}
	if co.TotalPrice == nil || *co.TotalPrice != 1849 {
		t.Errorf("totalPrice = %v", co.TotalPrice)
	}
	if co.LocalDomain == nil || !*co.LocalDomain {
		t.Errorf("localDomain = %v", co.LocalDomain)
	}
	if co.MonthlyVisitors == nil || *co.MonthlyVisitors != 120 {
		t.Errorf("monthlyVisitors = %v", co.MonthlyVisitors)
	}
	if co.InboundLinks == nil || *co.InboundLinks != 14 {
		t.Errorf("inboundLinks = %v", co.InboundLinks)
	}
	if co.ExpiredRevenue == nil || *co.ExpiredRevenue != 300 {
		t.Errorf("expiredRevenue = %v", co.ExpiredRevenue)
	}
}

func TestCloseoutGetUnavailable(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","available":false,"closeout":{"closeoutId":102,"domain":"example.com","price":899,"totalPrice":1849,"localDomain":false}}`)
	})

	res, err := c.Closeout.Get(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.Available {
		t.Errorf("available = true, want false")
	}
	if res.Closeout.LocalDomain == nil || *res.Closeout.LocalDomain {
		t.Errorf("localDomain = %v, want false", res.Closeout.LocalDomain)
	}
}

func TestCloseoutBuy(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/closeout/buy/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		m := decodeBody(t, r)
		if m["cost"] != float64(1849) {
			t.Errorf("cost = %v, want 1849", m["cost"])
		}
		if m["payWith"] != "usdc" || m["usdcCheckoutId"] != "chk_1" {
			t.Errorf("payWith/usdcCheckoutId = %v / %v", m["payWith"], m["usdcCheckoutId"])
		}
		if m["dryRun"] != true {
			t.Errorf("dryRun = %v, want true", m["dryRun"])
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","orderId":501,"closeoutId":101,"closeoutPrice":899,"renewalPrice":950,"totalPrice":1849,"message":"Dry run ok","warnings":["domain does not arrive immediately"]}`)
	})

	res, err := c.Closeout.Buy(context.Background(), "example.com", CloseoutBuyInput{
		Cost:           1849,
		PayWith:        "usdc",
		USDCCheckoutID: "chk_1",
		DryRun:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.OrderID != 501 || res.CloseoutID != 101 {
		t.Errorf("result = %+v", res)
	}
	if res.CloseoutPrice != 899 || res.RenewalPrice != 950 || res.TotalPrice != 1849 {
		t.Errorf("prices = %d/%d/%d", res.CloseoutPrice, res.RenewalPrice, res.TotalPrice)
	}
	if res.Message != "Dry run ok" {
		t.Errorf("message = %q", res.Message)
	}
	if len(res.Warnings) != 1 {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestCloseoutBuyOmitsOptionalFields(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		m := decodeBody(t, r)
		if m["cost"] != float64(0) {
			t.Errorf("cost = %v, want 0 present", m["cost"])
		}
		for _, k := range []string{"payWith", "usdcCheckoutId", "cardPaymentId", "dryRun"} {
			if _, ok := m[k]; ok {
				t.Errorf("%s should be omitted, got %v", k, m[k])
			}
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","orderId":502,"closeoutId":101,"closeoutPrice":899,"renewalPrice":950,"totalPrice":1849}`)
	})

	res, err := c.Closeout.Buy(context.Background(), "example.com", CloseoutBuyInput{})
	if err != nil {
		t.Fatal(err)
	}
	if res.OrderID != 502 {
		t.Errorf("orderId = %d", res.OrderID)
	}
}

func TestCloseoutBuyCardPaymentID(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		m := decodeBody(t, r)
		if m["cost"] != float64(1849) || m["payWith"] != "card" || m["cardPaymentId"] != "card_9" {
			t.Errorf("body = %v", m)
		}
		if _, ok := m["usdcCheckoutId"]; ok {
			t.Errorf("usdcCheckoutId should be omitted, got %v", m["usdcCheckoutId"])
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","orderId":503,"closeoutId":101,"closeoutPrice":899,"renewalPrice":950,"totalPrice":1849}`)
	})

	if _, err := c.Closeout.Buy(context.Background(), "example.com", CloseoutBuyInput{
		Cost:          1849,
		PayWith:       "card",
		CardPaymentID: "card_9",
	}); err != nil {
		t.Fatal(err)
	}
}
