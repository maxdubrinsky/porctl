package porkbun

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// maxResponseBytes caps how much of a response body we will read, guarding
// against a misbehaving or hostile endpoint. SSL bundles are the largest
// legitimate payload and are well under this limit.
const maxResponseBytes = 32 << 20 // 32 MiB

// apiStatus is the envelope every Porkbun response shares.
type apiStatus struct {
	Status   string   `json:"status"`
	Message  string   `json:"message,omitempty"`
	Code     string   `json:"code,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// do performs an authenticated POST to path (relative to the base URL), sending
// body as JSON with credentials merged in, and decodes a successful response
// into out. Both body and out may be nil.
func (c *Client) do(ctx context.Context, path string, body, out any) error {
	return c.doMethod(ctx, http.MethodPost, path, body, out)
}

func (c *Client) doGet(ctx context.Context, path string, query url.Values, out any) error {
	if enc := query.Encode(); enc != "" {
		if strings.Contains(path, "?") {
			path += "&" + enc
		} else {
			path += "?" + enc
		}
	}
	return c.doMethod(ctx, http.MethodGet, path, nil, out)
}

func (c *Client) doMethod(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if method == http.MethodPost {
		payload, err := c.authBody(body)
		if err != nil {
			return fmt.Errorf("porkbun: encode request: %w", err)
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("porkbun: build request: %w", err)
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	} else {
		if c.apiKey != "" {
			req.Header.Set("X-API-Key", c.apiKey)
		}
		if c.secretKey != "" {
			req.Header.Set("X-Secret-API-Key", c.secretKey)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("porkbun: %s: %w", path, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("porkbun: read response from %s: %w", path, err)
	}

	var st apiStatus
	_ = json.Unmarshal(data, &st) // best effort; the body is JSON in practice

	if resp.StatusCode >= http.StatusBadRequest || strings.EqualFold(st.Status, "ERROR") {
		return newAPIError(resp, data, st)
	}

	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("porkbun: decode response from %s: %w", path, err)
		}
	}
	return nil
}

// authBody marshals body to a JSON object and injects the API credentials,
// keeping credential handling in exactly one place. A nil body yields a bare
// credentials object.
func (c *Client) authBody(body any) ([]byte, error) {
	payload := map[string]json.RawMessage{}
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			if err := json.Unmarshal(b, &payload); err != nil {
				return nil, fmt.Errorf("request body must encode to a JSON object: %w", err)
			}
		}
	}
	payload["apikey"], _ = json.Marshal(c.apiKey)
	payload["secretapikey"], _ = json.Marshal(c.secretKey)
	return json.Marshal(payload)
}

// seg percent-escapes a single path segment (domain, id, record type,
// subdomain) so values like "*" cannot break out of their position.
func seg(s string) string { return url.PathEscape(s) }
