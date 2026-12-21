package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type aftermarketSearchInput struct {
	Query    string `json:"query" jsonschema:"a keyword or a full domain, e.g. coffee or coffee.com"`
	TLD      string `json:"tld,omitempty" jsonschema:"only listings on this TLD, with or without the leading dot"`
	SaleType string `json:"saleType,omitempty" jsonschema:"only this kind of listing: buy_now, make_offer, or auction"`
	PriceMin int    `json:"priceMin,omitempty" jsonschema:"minimum price in integer US cents"`
	PriceMax int    `json:"priceMax,omitempty" jsonschema:"maximum price in integer US cents"`
	Limit    int    `json:"limit,omitempty" jsonschema:"number of listings to return (1-200, default 50)"`
}

func registerAftermarketTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_aftermarket_search",
		Description: "Search aftermarket domain listings for a keyword or full domain, filtered by TLD, sale type, and price range.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in aftermarketSearchInput) (*mcp.CallToolResult, *porkbun.AftermarketSearchResult, error) {
		res, err := c.Aftermarket.Search(ctx, porkbun.AftermarketSearchOptions{
			Query:    in.Query,
			TLD:      in.TLD,
			SaleType: in.SaleType,
			PriceMin: in.PriceMin,
			PriceMax: in.PriceMax,
			Limit:    in.Limit,
		})
		return nil, res, err
	})
}
