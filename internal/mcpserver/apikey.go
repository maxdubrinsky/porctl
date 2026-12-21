package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type apiKeySharesOutput struct {
	Shares []porkbun.Share `json:"shares"`
}

func registerAPIKeyTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "porkbun_apikey_shares",
		Description: "List the account's site shares (created with /apikey/share), newest first: id, domain, " +
			"sharedWith, permissions, status (PENDING, ACTIVE, CLAIMED, REVOKED, EXPIRED), timestamps, and " +
			"for an ACTIVE share the shareUrl, QR code URL, share code, and handoff prompt when the calling " +
			"credential may hand them out.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *apiKeySharesOutput, error) {
		shares, err := c.APIKey.Shares(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &apiKeySharesOutput{Shares: shares}, nil
	})
}
