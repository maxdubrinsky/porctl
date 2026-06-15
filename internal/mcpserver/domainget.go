package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

func registerDomainGetTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_domain_get",
		Description: "Get metadata for a single domain in the account: status, expiry, auto-renew, WHOIS privacy, security lock, and API access.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.DomainDetail, error) {
		d, err := c.Domains.Get(ctx, in.Domain)
		return nil, d, err
	})
}
