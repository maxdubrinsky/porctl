package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// testClient spins up an httptest server running h and returns a Client wired
// to it with dummy credentials.
func testClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return NewClient("pk1_test", "sk1_secret", WithBaseURL(srv.URL))
}

func TestAuthInjectionAndPing(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(body, &m); err != nil {
			t.Fatalf("body not JSON object: %v", err)
		}
		if m["apikey"] != "pk1_test" || m["secretapikey"] != "sk1_secret" {
			t.Errorf("credentials not injected into body: %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","yourIp":"99.1.2.3","credentialsValid":true}`)
	})

	got, err := c.Ping(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.YourIP != "99.1.2.3" || !got.CredentialsValid {
		t.Errorf("ping = %+v", got)
	}
}

func TestDNSListDecodesQuirks(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/retrieve/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","cloudflare":"disabled","records":[
			{"id":"123","name":"www.example.com","type":"A","content":"1.2.3.4","ttl":"600","prio":null,"notes":null},
			{"id":"124","name":"example.com","type":"MX","content":"mail.example.com","ttl":3600,"prio":"10","notes":"primary"}
		]}`)
	})

	recs, err := c.DNS.List(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("len = %d, want 2", len(recs))
	}
	// ttl as string, prio null
	if recs[0].TTL != 600 {
		t.Errorf("recs[0].TTL = %d, want 600", recs[0].TTL)
	}
	if recs[0].Prio != 0 {
		t.Errorf("recs[0].Prio = %d, want 0 (null)", recs[0].Prio)
	}
	if recs[0].Notes != "" {
		t.Errorf("recs[0].Notes = %q, want empty (null)", recs[0].Notes)
	}
	// ttl as number, prio as string
	if recs[1].TTL != 3600 {
		t.Errorf("recs[1].TTL = %d, want 3600", recs[1].TTL)
	}
	if recs[1].Prio != 10 {
		t.Errorf("recs[1].Prio = %d, want 10", recs[1].Prio)
	}
}

func TestCreateReturnsID(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/create/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["type"] != "A" || m["content"] != "1.2.3.4" {
			t.Errorf("create body = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","id":123456789}`)
	})

	id, warnings, err := c.DNS.Create(context.Background(), "example.com", RecordInput{
		Name: "www", Type: "A", Content: "1.2.3.4",
	})
	if err != nil {
		t.Fatal(err)
	}
	if id != "123456789" {
		t.Errorf("id = %q, want 123456789", id)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func TestCreateConflictError(t *testing.T) {
	// Captured live: Porkbun reports a collision with existing records as a
	// "SUCCESS" envelope whose id field is an error object.
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","id":{"error":1,"message":"conflict","conflicting_records":[
			{"id":491620753,"type":"MX","name":"rpc.cafe","content":"mx1.forwardemail.net"},
			{"id":"491620798","type":"TXT","name":"rpc.cafe","content":"forward-email-site-verification=kMgJkzZlFN"}
		]},"requestId":"req-1"}`)
	})

	_, _, err := c.DNS.Create(context.Background(), "rpc.cafe", RecordInput{Type: "CNAME", Content: "pages.sr.ht"})
	e, ok := AsConflictError(err)
	if !ok {
		t.Fatalf("err = %v, want *ConflictError", err)
	}
	if e.Message != "conflict" || len(e.Records) != 2 {
		t.Fatalf("conflict = %+v", e)
	}
	// id as number and as string must both decode.
	if r := e.Records[0]; r.ID.String() != "491620753" || r.Type != "MX" || r.Name != "rpc.cafe" {
		t.Errorf("records[0] = %+v", r)
	}
	if r := e.Records[1]; r.ID.String() != "491620798" || r.Type != "TXT" {
		t.Errorf("records[1] = %+v", r)
	}
	want := "porkbun: conflict: MX rpc.cafe → mx1.forwardemail.net; TXT rpc.cafe → forward-email-site-verification=kMgJkzZlFN"
	if e.Error() != want {
		t.Errorf("Error() = %q\nwant      %q", e.Error(), want)
	}
}

func TestEditConflictError(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","id":{"error":1,"message":"conflict","conflicting_records":[
			{"id":1,"type":"MX","name":"example.com","content":"mail.example.com"}
		]}}`)
	})

	_, err := c.DNS.Edit(context.Background(), "example.com", "42", RecordInput{Type: "CNAME", Content: "elsewhere.example.net"})
	if _, ok := AsConflictError(err); !ok {
		t.Fatalf("err = %v, want *ConflictError", err)
	}
}

func TestErrorMapping(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "req-abc")
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"status":"ERROR","message":"Invalid domain.","code":"INVALID_DOMAIN"}`)
	})

	_, err := c.DNS.List(context.Background(), "nope")
	if err == nil {
		t.Fatal("expected error")
	}
	e, ok := AsError(err)
	if !ok {
		t.Fatalf("not *Error: %v", err)
	}
	if e.Code != "INVALID_DOMAIN" || e.HTTPStatus != 400 || e.RequestID != "req-abc" {
		t.Errorf("error = %+v", e)
	}
}

func TestRateLimitError(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"status":"ERROR","message":"slow down","code":"RATE_LIMIT_EXCEEDED","ttlRemaining":7}`)
	})

	_, err := c.Ping(context.Background())
	if !IsRateLimited(err) {
		t.Fatalf("IsRateLimited = false, err = %v", err)
	}
	e, _ := AsError(err)
	if e.RetryAfter != 7*time.Second {
		t.Errorf("RetryAfter = %v, want 7s", e.RetryAfter)
	}
}

func TestPricingCouponsArrayOrObject(t *testing.T) {
	// Empty array form (no coupons) must not break decoding.
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","pricing":{
			"com":{"registration":"11.08","renewal":"11.08","transfer":"11.08","coupons":[]},
			"app":{"registration":"14.00","renewal":"14.00","transfer":"14.00","coupons":{"registration":{"code":"FREE1","max_per_user":1,"first_year_only":"1","type":"amount","amount":"100"}}}
		}}`)
	})

	pricing, _, err := c.Pricing.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if pricing["com"].Registration != "11.08" {
		t.Errorf("com registration = %q", pricing["com"].Registration)
	}
	if len(pricing["com"].Coupons) != 0 {
		t.Errorf("com coupons should be empty, got %v", pricing["com"].Coupons)
	}
	if c := pricing["app"].Coupons["registration"]; c.Code != "FREE1" || !c.FirstYearOnly.Bool() {
		t.Errorf("app coupon = %+v", c)
	}
}

func TestByNameTypePathOmitsEmptySubdomain(t *testing.T) {
	var gotPath string
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		io.WriteString(w, `{"status":"SUCCESS","records":[]}`)
	})

	if _, err := c.DNS.ListByNameType(context.Background(), "example.com", "A", ""); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/dns/retrieveByNameType/example.com/A" {
		t.Errorf("apex path = %s", gotPath)
	}

	if _, err := c.DNS.ListByNameType(context.Background(), "example.com", "A", "www"); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/dns/retrieveByNameType/example.com/A/www" {
		t.Errorf("subdomain path = %s", gotPath)
	}
}
