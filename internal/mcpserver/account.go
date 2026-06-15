package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

// accountOutput bundles the account's API credit balance with its spend-control
// settings. All monetary amounts are in US cents.
type accountOutput struct {
	Balance  *porkbun.AccountBalance `json:"balance"`
	Settings *porkbun.APISettings    `json:"settings"`
}

// registerAccountTools wires the read-only account/spend-guard tool.
func registerAccountTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "porkbun_account",
		Description: "Get the Porkbun account's API credit balance and spend-control settings " +
			"(monthly spend and limit, auto-topup, low-balance alert). All amounts are in cents. " +
			"A key-holding agent can spend up to the balance, and auto-topup lets the account " +
			"refill itself; a $0 balance with auto-topup off makes the account unspendable.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *accountOutput, error) {
		balance, err := c.Balance(ctx)
		if err != nil {
			return nil, nil, err
		}
		settings, err := c.APISettings(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &accountOutput{Balance: balance, Settings: settings}, nil
	})
}
