package porkbun

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func transportClient(t *testing.T, status int, body string, check func(*http.Request)) *Client {
	t.Helper()
	return NewClient("pk_test", "sk_test",
		WithBaseURL("https://api.example.test/v3"),
		WithUserAgent("porctl-test"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if check != nil {
				check(r)
			}
			return &http.Response{
				StatusCode: status,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    r,
			}, nil
		})}),
	)
}

func TestTransportGETAuthQueryAndHeaders(t *testing.T) {
	c := transportClient(t, http.StatusOK, `{"status":"SUCCESS","records":[]}`, func(r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if got := r.URL.Query().Get("q"); got != "a value" {
			t.Errorf("query q = %q, want %q", got, "a value")
		}
		if got := r.URL.Query().Get("existing"); got != "yes" {
			t.Errorf("query existing = %q, want %q", got, "yes")
		}
		if r.Header.Get("X-API-Key") != "pk_test" || r.Header.Get("X-Secret-API-Key") != "sk_test" {
			t.Errorf("GET credentials not sent in headers")
		}
		if r.Header.Get("Content-Type") != "" {
			t.Errorf("GET unexpectedly has Content-Type %q", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Accept") != "application/json" || r.Header.Get("User-Agent") != "porctl-test" {
			t.Errorf("Accept/User-Agent = %q/%q", r.Header.Get("Accept"), r.Header.Get("User-Agent"))
		}
	})

	var out struct {
		Status string `json:"status"`
	}
	if err := c.doGet(context.Background(), "/dns/retrieve/example.com?existing=yes", url.Values{"q": {"a value"}}, &out); err != nil {
		t.Fatal(err)
	}
	if out.Status != "SUCCESS" {
		t.Errorf("decoded status = %q", out.Status)
	}
}

func TestTransportPOSTCredentialsAndPayload(t *testing.T) {
	c := transportClient(t, http.StatusOK, `{"status":"SUCCESS"}`, func(r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("X-API-Key") != "" || r.Header.Get("X-Secret-API-Key") != "" {
			t.Error("POST credentials should be in the JSON body, not headers")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("body is not JSON: %v", err)
		}
		if payload["apikey"] != "pk_test" || payload["secretapikey"] != "sk_test" {
			t.Errorf("credentials = %v", payload)
		}
		if payload["domain"] != "example.com" || payload["type"] != "A" {
			t.Errorf("payload fields not preserved: %v", payload)
		}
	})

	if err := c.do(context.Background(), "/dns/create/example.com", map[string]string{
		"domain": "example.com",
		"type":   "A",
	}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestTransportPOSTRejectsNonObjectBody(t *testing.T) {
	called := false
	c := NewClient("pk", "sk", WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		called = true
		return nil, errors.New("unexpected request")
	})}))

	err := c.do(context.Background(), "/dns/create/example.com", []string{"not", "an", "object"}, nil)
	if err == nil || !strings.Contains(err.Error(), "must encode to a JSON object") {
		t.Fatalf("error = %v, want non-object body rejection", err)
	}
	if called {
		t.Error("HTTP transport called for invalid request body")
	}
}

func TestTransportRejectsMalformedSuccessResponse(t *testing.T) {
	c := transportClient(t, http.StatusOK, `not json`, nil)
	var out map[string]any
	if err := c.do(context.Background(), "/dns/retrieve/example.com", nil, &out); err == nil || !strings.Contains(err.Error(), "decode response") {
		t.Fatalf("error = %v, want decode failure", err)
	}
}

func TestTransportErrorRequestIDAndRetryAfter(t *testing.T) {
	c := NewClient("pk", "sk",
		WithBaseURL("https://api.example.test"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header: http.Header{
					"X-Request-Id": {"req-header"},
					"Retry-After":  {"12"},
				},
				Body:    io.NopCloser(strings.NewReader(`{"status":"ERROR","message":"slow down","code":"RATE_LIMIT_EXCEEDED","requestId":"req-body"}`)),
				Request: r,
			}, nil
		})}),
	)

	_, err := c.Ping(context.Background())
	e, ok := AsError(err)
	if !ok {
		t.Fatalf("error = %v, want *Error", err)
	}
	if !IsRateLimited(err) {
		t.Error("IsRateLimited did not classify the rate-limit response")
	}
	if !IsAuth(&Error{Code: "API_KEY_REQUIRED"}) {
		t.Error("IsAuth did not classify an API-key error")
	}
	if e.RequestID != "req-header" || e.RetryAfter != 12*time.Second {
		t.Errorf("request ID/retry after = %q/%v", e.RequestID, e.RetryAfter)
	}
}

func TestTransportContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := NewClient("pk", "sk", WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, r.Context().Err()
	})}))
	if err := c.do(ctx, "/dns/retrieve/example.com", nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
