package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func cleanAPIKeyCloseoutEnv(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if v, ok := os.LookupEnv("PORCTL_READONLY"); ok {
		os.Unsetenv("PORCTL_READONLY")
		t.Cleanup(func() { os.Setenv("PORCTL_READONLY", v) })
	}
}

func runAPIKeyCloseoutCLI(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := NewRootCommand("test")
	var out, errBuf bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errBuf)
	cmd.SetIn(strings.NewReader("n\n"))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), errBuf.String(), err
}

func TestAPIKeyCloseoutMutatingCommandsRegistered(t *testing.T) {
	NewRootCommand("test")
	for _, key := range []string{"apikey claim", "apikey share", "apikey revoke-share", "apikey revoke", "closeout buy"} {
		if !mutatingCommands[key] {
			t.Errorf("mutatingCommands[%q] = false, want true", key)
		}
	}
	for _, key := range []string{"apikey shares", "closeout search", "closeout get"} {
		if mutatingCommands[key] {
			t.Errorf("mutatingCommands[%q] = true, want false (read-only command)", key)
		}
	}
}

func TestAPIKeyCloseoutReadOnlyRefusesMutations(t *testing.T) {
	cleanAPIKeyCloseoutEnv(t)
	t.Setenv("PORCTL_READONLY", "1")

	cases := [][]string{
		{"apikey", "revoke", "--yes", "--api-key", "pk", "--secret-key", "sk"},
		{"apikey", "claim", "some-token"},
		{"apikey", "share", "example.com", "--with", "Sarah", "--api-key", "pk", "--secret-key", "sk"},
		{"apikey", "revoke-share", "7", "--yes", "--api-key", "pk", "--secret-key", "sk"},
		{"closeout", "buy", "example.com", "--cost", "1849", "--yes", "--api-key", "pk", "--secret-key", "sk"},
	}
	for _, args := range cases {
		_, _, err := runAPIKeyCloseoutCLI(t, args...)
		if err == nil || !strings.Contains(err.Error(), "read-only") {
			t.Errorf("args %v: err = %v, want read-only refusal", args, err)
		}
	}
}

func TestAPIKeyRevokeRequiresYes(t *testing.T) {
	cleanAPIKeyCloseoutEnv(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		io.WriteString(w, `{"status":"SUCCESS"}`)
	}))
	defer srv.Close()

	_, stderr, err := runAPIKeyCloseoutCLI(t,
		"apikey", "revoke",
		"--api-key", "pk", "--secret-key", "sk", "--base-url", srv.URL)
	if calls.Load() != 0 {
		t.Fatalf("server called %d times without --yes", calls.Load())
	}
	if err != nil {
		if !strings.Contains(err.Error(), "--yes") {
			t.Errorf("err = %v, want refusal mentioning --yes", err)
		}
	} else if !strings.Contains(stderr, "Aborted") {
		t.Errorf("no error and no abort message; stderr = %q", stderr)
	}
}

func TestCloseoutBuyRequiresYes(t *testing.T) {
	cleanAPIKeyCloseoutEnv(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		io.WriteString(w, `{"status":"SUCCESS"}`)
	}))
	defer srv.Close()

	_, stderr, err := runAPIKeyCloseoutCLI(t,
		"closeout", "buy", "example.com", "--cost", "1849",
		"--api-key", "pk", "--secret-key", "sk", "--base-url", srv.URL)
	if calls.Load() != 0 {
		t.Fatalf("server called %d times without --yes", calls.Load())
	}
	if err != nil {
		if !strings.Contains(err.Error(), "--yes") {
			t.Errorf("err = %v, want refusal mentioning --yes", err)
		}
	} else if !strings.Contains(stderr, "Aborted") {
		t.Errorf("no error and no abort message; stderr = %q", stderr)
	}
}

func TestCloseoutSearchCLI(t *testing.T) {
	cleanAPIKeyCloseoutEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/closeout/search" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("query") != "invest" || q.Get("priceMax") != "1000" {
			t.Errorf("filters = %v", q)
		}
		io.WriteString(w, `{"status":"SUCCESS","count":1,"totalAvailable":1,"start":0,"limit":100,"closeouts":[
			{"closeoutId":101,"domain":"invest.org","tld":"org","price":899,"age":12,"registrationDate":"2014-05-01T00:00:00Z","endTime":"2026-12-28T00:00:00Z","isIdn":false}
		]}`)
	}))
	defer srv.Close()

	out, _, err := runAPIKeyCloseoutCLI(t,
		"closeout", "search", "--query", "invest", "--price-max", "1000",
		"--api-key", "pk", "--secret-key", "sk", "--base-url", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "invest.org") || !strings.Contains(out, "$8.99") {
		t.Errorf("table output = %q", out)
	}

	jsonOut, _, err := runAPIKeyCloseoutCLI(t,
		"closeout", "search", "--query", "invest", "--price-max", "1000", "-o", "json",
		"--api-key", "pk", "--secret-key", "sk", "--base-url", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		TotalAvailable int `json:"totalAvailable"`
		Closeouts      []struct {
			Domain string `json:"domain"`
			Price  int    `json:"price"`
		} `json:"closeouts"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &decoded); err != nil {
		t.Fatalf("json output: %v (%s)", err, jsonOut)
	}
	if decoded.TotalAvailable != 1 || len(decoded.Closeouts) != 1 || decoded.Closeouts[0].Domain != "invest.org" || decoded.Closeouts[0].Price != 899 {
		t.Errorf("decoded = %+v", decoded)
	}
}

func TestAPIKeySharesCLI(t *testing.T) {
	cleanAPIKeyCloseoutEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/apikey/shares" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","shares":[
			{"id":7,"domain":"example.com","sharedWith":"Sarah","permissions":"site","status":"ACTIVE","created":"2026-12-20T10:00:00Z","expires":null,"claimedVia":null}
		]}`)
	}))
	defer srv.Close()

	out, _, err := runAPIKeyCloseoutCLI(t,
		"apikey", "shares", "--api-key", "pk", "--secret-key", "sk", "--base-url", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "example.com") || !strings.Contains(out, "Sarah") || !strings.Contains(out, "ACTIVE") {
		t.Errorf("table output = %q", out)
	}
}

func TestAPIKeyClaimCLINeedsNoCreds(t *testing.T) {
	cleanAPIKeyCloseoutEnv(t)
	t.Setenv("PORKBUN_API_KEY", "")
	t.Setenv("PORKBUN_SECRET_KEY", "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if body["shareToken"] != "share-tok-1" {
			t.Errorf("shareToken = %v", body["shareToken"])
		}
		io.WriteString(w, `{"status":"SUCCESS","apikey":"pk1_site","secretapikey":"sk1_site","domain":"example.com","permissions":"site","product":"cloudWordPress","accessUntil":null}`)
	}))
	defer srv.Close()

	out, _, err := runAPIKeyCloseoutCLI(t, "apikey", "claim", "share-tok-1", "--base-url", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "pk1_site") || !strings.Contains(out, "sk1_site") {
		t.Errorf("claim output = %q", out)
	}
}
