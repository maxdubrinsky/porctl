package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func decodeBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("body not JSON object: %v (%s)", err, data)
	}
	return m
}

func TestAPIKeyClaim(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/apikey/claim" {
			t.Errorf("path = %s", r.URL.Path)
		}
		m := decodeBody(t, r)
		if m["shareToken"] != "share-tok-1" {
			t.Errorf("shareToken = %v", m["shareToken"])
		}
		io.WriteString(w, `{"status":"SUCCESS","apikey":"pk1_site","secretapikey":"sk1_site","domain":"example.com","permissions":"site","product":"cloudWordPress","message":"Claimed","accessUntil":"2027-01-02T03:04:05Z"}`)
	})

	res, err := c.APIKey.Claim(context.Background(), "share-tok-1")
	if err != nil {
		t.Fatal(err)
	}
	if res.APIKey != "pk1_site" || res.SecretAPIKey != "sk1_site" {
		t.Errorf("keys = %q / %q", res.APIKey, res.SecretAPIKey)
	}
	if res.Domain != "example.com" || res.Permissions != "site" || res.Product != "cloudWordPress" {
		t.Errorf("claim = %+v", res)
	}
	if res.Message != "Claimed" {
		t.Errorf("message = %q", res.Message)
	}
	if res.AccessUntil == nil || *res.AccessUntil != "2027-01-02T03:04:05Z" {
		t.Errorf("accessUntil = %v", res.AccessUntil)
	}
}

func TestAPIKeyClaimNullAccessUntil(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","apikey":"pk1_site","secretapikey":"sk1_site","domain":"example.com","permissions":"site","product":"managedLinks","accessUntil":null}`)
	})

	res, err := c.APIKey.Claim(context.Background(), "tok")
	if err != nil {
		t.Fatal(err)
	}
	if res.AccessUntil != nil {
		t.Errorf("accessUntil = %v, want nil", *res.AccessUntil)
	}
}

func TestAPIKeyRevoke(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/apikey/revoke" {
			t.Errorf("path = %s", r.URL.Path)
		}
		m := decodeBody(t, r)
		if m["confirm"] != "revoke" {
			t.Errorf("confirm = %v, want revoke", m["confirm"])
		}
		if m["dryRun"] != true {
			t.Errorf("dryRun = %v, want true", m["dryRun"])
		}
		if m["apikey"] != "pk1_test" || m["secretapikey"] != "sk1_secret" {
			t.Errorf("credentials missing: %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","revoked":{"title":"deploy bot","apikey":"pk1_abc...","connectedApp":true},"message":"Would revoke"}`)
	})

	res, err := c.APIKey.Revoke(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Revoked.Title != "deploy bot" || res.Revoked.APIKey != "pk1_abc..." || !res.Revoked.ConnectedApp {
		t.Errorf("revoked = %+v", res.Revoked)
	}
	if res.Message != "Would revoke" {
		t.Errorf("message = %q", res.Message)
	}
}

func TestAPIKeyRevokeOmitsDryRunWhenFalse(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		m := decodeBody(t, r)
		if m["confirm"] != "revoke" {
			t.Errorf("confirm = %v, want revoke", m["confirm"])
		}
		if _, ok := m["dryRun"]; ok {
			t.Errorf("dryRun should be omitted, got %v", m["dryRun"])
		}
		io.WriteString(w, `{"status":"SUCCESS","revoked":{"title":"","apikey":"pk1_abc...","connectedApp":false}}`)
	})

	res, err := c.APIKey.Revoke(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Revoked.ConnectedApp {
		t.Errorf("connectedApp = true, want false")
	}
}

func TestAPIKeyRevokeShare(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/apikey/revokeShare" {
			t.Errorf("path = %s", r.URL.Path)
		}
		bodies = append(bodies, decodeBody(t, r))
		io.WriteString(w, `{"status":"SUCCESS","id":42,"message":"Share revoked"}`)
	})

	res, err := c.APIKey.RevokeShare(context.Background(), 42, true)
	if err != nil {
		t.Fatal(err)
	}
	if res.ID != 42 || res.Message != "Share revoked" {
		t.Errorf("result = %+v", res)
	}
	if _, err := c.APIKey.RevokeShare(context.Background(), 42, false); err != nil {
		t.Fatal(err)
	}

	if len(bodies) != 2 {
		t.Fatalf("requests = %d, want 2", len(bodies))
	}
	if bodies[0]["id"] != float64(42) {
		t.Errorf("id = %v, want 42", bodies[0]["id"])
	}
	if bodies[0]["dryRun"] != true {
		t.Errorf("dryRun = %v, want true", bodies[0]["dryRun"])
	}
	if _, ok := bodies[1]["dryRun"]; ok {
		t.Errorf("dryRun should be omitted on live revoke, got %v", bodies[1]["dryRun"])
	}
	if bodies[1]["id"] != float64(42) {
		t.Errorf("id = %v, want 42", bodies[1]["id"])
	}
}

func TestAPIKeyShare(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/apikey/share" {
			t.Errorf("path = %s", r.URL.Path)
		}
		m := decodeBody(t, r)
		if m["domain"] != "example.com" || m["sharedWith"] != "Sarah" {
			t.Errorf("domain/sharedWith = %v / %v", m["domain"], m["sharedWith"])
		}
		if m["claimHours"] != float64(48) || m["accessHours"] != float64(72) {
			t.Errorf("hours = %v / %v", m["claimHours"], m["accessHours"])
		}
		if m["dryRun"] != true {
			t.Errorf("dryRun = %v, want true", m["dryRun"])
		}
		io.WriteString(w, `{"status":"SUCCESS","shareId":7,"domain":"example.com","sharedWith":"Sarah","approveUrl":"https://porkbun.com/share/approve/xyz","expires":"2026-12-22T12:00:00Z","message":"Share created","accessHours":72}`)
	})

	res, err := c.APIKey.Share(context.Background(), ShareInput{
		Domain:      "example.com",
		SharedWith:  "Sarah",
		ClaimHours:  48,
		AccessHours: 72,
		DryRun:      true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ShareID != 7 || res.Domain != "example.com" || res.SharedWith != "Sarah" {
		t.Errorf("result = %+v", res)
	}
	if res.ApproveURL != "https://porkbun.com/share/approve/xyz" || res.Expires != "2026-12-22T12:00:00Z" {
		t.Errorf("approve/expires = %q / %q", res.ApproveURL, res.Expires)
	}
	if res.AccessHours == nil || *res.AccessHours != 72 {
		t.Errorf("accessHours = %v", res.AccessHours)
	}
}

func TestAPIKeyShareOmitsOptionalFields(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		m := decodeBody(t, r)
		if m["domain"] != "example.com" || m["sharedWith"] != "Alex" {
			t.Errorf("domain/sharedWith = %v / %v", m["domain"], m["sharedWith"])
		}
		for _, k := range []string{"claimHours", "accessHours", "dryRun"} {
			if _, ok := m[k]; ok {
				t.Errorf("%s should be omitted, got %v", k, m[k])
			}
		}
		io.WriteString(w, `{"status":"SUCCESS","shareId":8,"domain":"example.com","sharedWith":"Alex","approveUrl":"https://porkbun.com/share/approve/abc","expires":"2026-12-22T12:00:00Z","accessHours":null}`)
	})

	res, err := c.APIKey.Share(context.Background(), ShareInput{Domain: "example.com", SharedWith: "Alex"})
	if err != nil {
		t.Fatal(err)
	}
	if res.AccessHours != nil {
		t.Errorf("accessHours = %v, want nil", *res.AccessHours)
	}
}

func TestAPIKeyShares(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/apikey/shares" {
			t.Errorf("path = %s", r.URL.Path)
		}
		m := decodeBody(t, r)
		if m["apikey"] != "pk1_test" || m["secretapikey"] != "sk1_secret" {
			t.Errorf("credentials missing: %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","shares":[
			{"id":7,"domain":"example.com","sharedWith":"Sarah","permissions":"site","status":"ACTIVE","created":"2026-12-20T10:00:00Z","expires":"2026-12-21T10:00:00Z","approved":"2026-12-20T11:00:00Z","claimed":null,"claimedVia":null,"shareUrl":"https://porkbun.com/share/tok","qrCodeUrl":"https://porkbun.com/qr.svg","shareCode":"ABCD-2345","handoffPrompt":"Connect to example.com","accessHours":null,"accessUntil":null},
			{"id":8,"domain":"example.org","sharedWith":"Alex","permissions":"site","status":"CLAIMED","created":"2026-12-19T10:00:00Z","expires":null,"approved":"2026-12-19T11:00:00Z","claimed":"2026-12-19T12:00:00Z","claimedVia":"api","shareUrlNote":"Your key cannot hand out the link","accessHours":48,"accessUntil":"2026-12-21T12:00:00Z"}
		]}`)
	})

	shares, err := c.APIKey.Shares(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(shares) != 2 {
		t.Fatalf("len = %d, want 2", len(shares))
	}
	s := shares[0]
	if s.ID != 7 || s.Domain != "example.com" || s.SharedWith != "Sarah" || s.Permissions != "site" || s.Status != "ACTIVE" {
		t.Errorf("share[0] = %+v", s)
	}
	if s.Expires == nil || *s.Expires != "2026-12-21T10:00:00Z" {
		t.Errorf("expires = %v", s.Expires)
	}
	if s.Claimed != nil || s.ClaimedVia != nil {
		t.Errorf("claimed fields = %v / %v, want nil", s.Claimed, s.ClaimedVia)
	}
	if s.ShareURL != "https://porkbun.com/share/tok" || s.QRCodeURL != "https://porkbun.com/qr.svg" || s.ShareCode != "ABCD-2345" || s.HandoffPrompt != "Connect to example.com" {
		t.Errorf("share[0] extras = %+v", s)
	}
	if s.AccessHours != nil || s.AccessUntil != nil {
		t.Errorf("access = %v / %v, want nil", s.AccessHours, s.AccessUntil)
	}

	s2 := shares[1]
	if s2.ID != 8 || s2.Status != "CLAIMED" {
		t.Errorf("share[1] = %+v", s2)
	}
	if s2.ClaimedVia == nil || *s2.ClaimedVia != "api" {
		t.Errorf("claimedVia = %v", s2.ClaimedVia)
	}
	if s2.ShareURLNote != "Your key cannot hand out the link" {
		t.Errorf("shareUrlNote = %q", s2.ShareURLNote)
	}
	if s2.AccessHours == nil || *s2.AccessHours != 48 {
		t.Errorf("accessHours = %v", s2.AccessHours)
	}
	if s2.AccessUntil == nil || *s2.AccessUntil != "2026-12-21T12:00:00Z" {
		t.Errorf("accessUntil = %v", s2.AccessUntil)
	}
}
