package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type glueListInput struct {
	Domain string `json:"domain" jsonschema:"the domain to list glue records for"`
}

type glueListOutput struct {
	Hosts []porkbun.GlueRecord `json:"hosts"`
}

// registerGlueTools wires the read-only glue-record operations as MCP tools.
func registerGlueTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_glue_list",
		Description: "List glue records (host objects) for a domain, with their IPv4 and IPv6 addresses.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in glueListInput) (*mcp.CallToolResult, *glueListOutput, error) {
		hosts, err := c.Domains.GetGlue(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, &glueListOutput{Hosts: hosts}, nil
	})
}
