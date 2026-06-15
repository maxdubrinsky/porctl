package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type forwardListInput struct {
	Domain string `json:"domain" jsonschema:"the domain to list URL forwards for"`
}

type forwardListOutput struct {
	Forwards []porkbun.URLForward `json:"forwards"`
}

// registerForwardingTools wires the read-only URL forwarding operations as MCP
// tools.
func registerForwardingTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_forward_list",
		Description: "List active URL forwards for a domain, including destination, redirect type, and path/wildcard settings.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in forwardListInput) (*mcp.CallToolResult, *forwardListOutput, error) {
		forwards, err := c.Domains.GetURLForwarding(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, &forwardListOutput{Forwards: forwards}, nil
	})
}
