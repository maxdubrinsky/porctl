package porkbun

import "context"

// PingResult is the response from [Client.Ping].
type PingResult struct {
	// YourIP is the public IP address the request originated from.
	YourIP string `json:"yourIp"`
	// CredentialsValid is true when valid credentials were supplied.
	CredentialsValid bool     `json:"credentialsValid"`
	Account          string   `json:"account,omitempty"`
	Scopes           []string `json:"scopes,omitempty"`
	Domains          []string `json:"domains,omitempty"`
}

// Ping validates the configured credentials and returns the caller's public IP
// address. It is the cheapest way to confirm a key pair works.
func (c *Client) Ping(ctx context.Context) (*PingResult, error) {
	var r PingResult
	if err := c.do(ctx, "/ping", nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// IP returns the caller's public IP address. It requires no credentials and is
// handy for dynamic-DNS workflows.
func (c *Client) IP(ctx context.Context) (string, error) {
	var r struct {
		YourIP string `json:"yourIp"`
	}
	if err := c.do(ctx, "/ip", nil, &r); err != nil {
		return "", err
	}
	return r.YourIP, nil
}
