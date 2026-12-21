package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestSandboxReset(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/sandbox/reset" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["apikey"] != "pk1_test" || m["secretapikey"] != "sk1_secret" {
			t.Errorf("credentials = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","message":"Sandbox reset","domainsCleared":3,"balance":100000,"sandbox":true}`)
	})

	res, err := c.Sandbox.Reset(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.DomainsCleared != 3 || res.Balance != 100000 || !res.Sandbox || res.Message != "Sandbox reset" {
		t.Errorf("result = %+v", res)
	}
}

func TestSandboxTopup(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/sandbox/topup" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["amount"] != float64(50000) {
			t.Errorf("amount = %v", m["amount"])
		}
		io.WriteString(w, `{"status":"SUCCESS","granted":50000,"balance":150000,"display":"$1500.00","sandbox":true}`)
	})

	res, err := c.Sandbox.Topup(context.Background(), 50000)
	if err != nil {
		t.Fatal(err)
	}
	if res.Granted != 50000 || res.Balance != 150000 || res.Display != "$1500.00" || !res.Sandbox {
		t.Errorf("result = %+v", res)
	}
}

func TestSandboxTopupDefault(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if _, ok := m["amount"]; ok {
			t.Errorf("amount should be omitted: %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","granted":100000,"balance":200000,"sandbox":true}`)
	})

	res, err := c.Sandbox.Topup(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Granted != 100000 || res.Balance != 200000 {
		t.Errorf("result = %+v", res)
	}
}

func TestSandboxTriggerWebhook(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/sandbox/triggerWebhook" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["eventType"] != "domain.expiring" || m["domain"] != "example.org" {
			t.Errorf("body = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","event":"domain.expiring","data":{"domain":"example.org"},
			"endpointsRegistered":2,"message":"Enqueued","sandbox":true}`)
	})

	res, err := c.Sandbox.TriggerWebhook(context.Background(), "domain.expiring", "example.org")
	if err != nil {
		t.Fatal(err)
	}
	if res.Event != "domain.expiring" || res.Data["domain"] != "example.org" || res.EndpointsRegistered != 2 || !res.Sandbox {
		t.Errorf("result = %+v", res)
	}
}

func TestSandboxTriggerWebhookOmitsEmptyDomain(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["eventType"] != "dns.record.created" {
			t.Errorf("eventType = %v", m["eventType"])
		}
		if _, ok := m["domain"]; ok {
			t.Errorf("domain should be omitted: %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","event":"dns.record.created","endpointsRegistered":0,"sandbox":true}`)
	})

	res, err := c.Sandbox.TriggerWebhook(context.Background(), "dns.record.created", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Event != "dns.record.created" || res.EndpointsRegistered != 0 {
		t.Errorf("result = %+v", res)
	}
}

func TestMockList(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/mock" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","mock":true,"count":2,"endpoints":[
			{"method":"POST","path":"/domain/listAll","summary":"List domains","mockUrl":"https://api.porkbun.com/api/json/v3/mock/domain/listAll"},
			{"method":"POST","path":"/dns/create/{domain}","summary":"Create DNS record","mockUrl":"https://api.porkbun.com/api/json/v3/mock/dns/create/example.com"}
		]}`)
	})

	dir, err := c.Sandbox.MockList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !dir.Mock || dir.Count != 2 || len(dir.Endpoints) != 2 {
		t.Errorf("directory = %+v", dir)
	}
	if dir.Endpoints[0].Path != "/domain/listAll" || dir.Endpoints[1].MockURL == "" || dir.Endpoints[0].Method != "POST" {
		t.Errorf("endpoints = %+v", dir.Endpoints)
	}
}

func TestMockGet(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		q := r.URL.Query()
		switch r.URL.Path {
		case "/mock/domain/listAll":
			if q.Has("status") {
				t.Errorf("status should be omitted: %v", q)
			}
			io.WriteString(w, `{"status":"SUCCESS","domains":[{"domain":"example.com"}]}`)
		case "/mock/dns/create/example.com":
			if q.Get("status") != "error" {
				t.Errorf("status = %q, want error", q.Get("status"))
			}
			io.WriteString(w, `{"status":"SUCCESS","example":true,"code":"ERROR_SHAPE"}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	out, err := c.Sandbox.MockGet(context.Background(), "domain/listAll", "")
	if err != nil {
		t.Fatal(err)
	}
	if out["status"] != "SUCCESS" {
		t.Errorf("out = %v", out)
	}
	domains, ok := out["domains"].([]any)
	if !ok || len(domains) != 1 {
		t.Errorf("domains = %v", out["domains"])
	}

	out, err = c.Sandbox.MockGet(context.Background(), "/dns/create/example.com", "error")
	if err != nil {
		t.Fatal(err)
	}
	if out["example"] != true || out["code"] != "ERROR_SHAPE" {
		t.Errorf("out = %v", out)
	}
}

func TestMockGetRequiresPath(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to %s", r.URL.Path)
	})

	if _, err := c.Sandbox.MockGet(context.Background(), "/", ""); err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestMockGetRejectsInvalidSegments(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to %s", r.URL.Path)
	})

	paths := []string{
		"",
		"../domain/listAll",
		"domain/../listAll",
		"./domain/listAll",
		"domain/./listAll",
		"domain//listAll",
		`domain\listAll`,
		`domain/listAll\`,
	}
	for _, path := range paths {
		if _, err := c.Sandbox.MockGet(context.Background(), path, ""); err == nil {
			t.Errorf("MockGet(%q) = nil error, want rejection", path)
		}
	}
}
