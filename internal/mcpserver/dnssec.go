package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type dnssecListOutput struct {
	Records []porkbun.DNSSECRecord `json:"records"`
}

// registerDNSSECTools wires the read-only registry DNSSEC operations as MCP
// tools.
func registerDNSSECTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_dnssec_list",
		Description: "List the registry DNSSEC records (DS / key data) for a domain.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *dnssecListOutput, error) {
		recs, err := c.DNS.GetDNSSEC(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, &dnssecListOutput{Records: recs}, nil
	})
}
