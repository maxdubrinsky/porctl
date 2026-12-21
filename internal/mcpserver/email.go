package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

func registerEmailTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_email_list_forwards",
		Description: "List email forwards on a domain, with destinations, forward limits, and whether the apex MX records point at Porkbun forwarding.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.EmailForwards, error) {
		res, err := c.Email.GetForwards(ctx, in.Domain)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_email_list_mailboxes",
		Description: "List email hosting mailboxes on a domain, including mailboxes waiting to be set up, the mailbox price, and mail client settings.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.EmailMailboxes, error) {
		res, err := c.Email.GetMailboxes(ctx, in.Domain)
		return nil, res, err
	})
}
