package porkbun

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type SandboxService struct {
	client *Client
}

func newSandboxService(c *Client) *SandboxService {
	return &SandboxService{client: c}
}

type SandboxResetResult struct {
	apiStatus
	DomainsCleared int  `json:"domainsCleared"`
	Balance        int  `json:"balance"`
	Sandbox        bool `json:"sandbox"`
}

func (s *SandboxService) Reset(ctx context.Context) (*SandboxResetResult, error) {
	var r SandboxResetResult
	if err := s.client.do(ctx, "/sandbox/reset", nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type SandboxTopupResult struct {
	apiStatus
	Granted int    `json:"granted"`
	Balance int    `json:"balance"`
	Display string `json:"display,omitempty"`
	Sandbox bool   `json:"sandbox"`
}

func (s *SandboxService) Topup(ctx context.Context, amount int) (*SandboxTopupResult, error) {
	body := map[string]any{}
	if amount > 0 {
		body["amount"] = amount
	}
	var r SandboxTopupResult
	if err := s.client.do(ctx, "/sandbox/topup", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type SandboxTriggerWebhookResult struct {
	apiStatus
	Event               string         `json:"event"`
	Data                map[string]any `json:"data,omitempty"`
	EndpointsRegistered int            `json:"endpointsRegistered"`
	Sandbox             bool           `json:"sandbox"`
}

func (s *SandboxService) TriggerWebhook(ctx context.Context, eventType, domain string) (*SandboxTriggerWebhookResult, error) {
	body := map[string]any{"eventType": eventType}
	if domain != "" {
		body["domain"] = domain
	}
	var r SandboxTriggerWebhookResult
	if err := s.client.do(ctx, "/sandbox/triggerWebhook", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type MockEndpoint struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
	MockURL string `json:"mockUrl"`
}

type MockDirectory struct {
	apiStatus
	Mock      bool           `json:"mock"`
	Count     int            `json:"count"`
	Endpoints []MockEndpoint `json:"endpoints"`
}

func (s *SandboxService) MockList(ctx context.Context) (*MockDirectory, error) {
	var r MockDirectory
	if err := s.client.doGet(ctx, "/mock", nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *SandboxService) MockGet(ctx context.Context, path, status string) (map[string]any, error) {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil, fmt.Errorf("porkbun: mock path is required")
	}
	parts := strings.Split(trimmed, "/")
	for i, p := range parts {
		if p == "" || p == "." || p == ".." || strings.Contains(p, "\\") {
			return nil, fmt.Errorf("porkbun: invalid mock path %q", path)
		}
		parts[i] = seg(p)
	}
	q := url.Values{}
	if status != "" {
		q.Set("status", status)
	}
	var out map[string]any
	if err := s.client.doGet(ctx, "/mock/"+strings.Join(parts, "/"), q, &out); err != nil {
		return nil, err
	}
	return out, nil
}
