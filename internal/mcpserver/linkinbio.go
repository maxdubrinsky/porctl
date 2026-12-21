package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

func registerLinkInBioTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_linkinbio_get",
		Description: "Get a domain's Link in Bio page: public URL, plan and features, profile, links in display order with their ids, social icons, appearance, and settings.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.LinkInBio, error) {
		page, err := c.LinkInBio.Get(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, page, nil
	})
}
