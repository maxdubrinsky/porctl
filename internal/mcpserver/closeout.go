package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type closeoutSearchInput struct {
	Query         string `json:"query,omitempty" jsonschema:"optional keyword match on the domain name"`
	TLD           string `json:"tld,omitempty" jsonschema:"optional single TLD, with or without the leading dot"`
	NameLength    *int   `json:"nameLength,omitempty" jsonschema:"optional exact SLD character count"`
	AgeMin        *int   `json:"ageMin,omitempty" jsonschema:"optional minimum domain age in years"`
	AgeMax        *int   `json:"ageMax,omitempty" jsonschema:"optional maximum domain age in years"`
	PriceMin      *int   `json:"priceMin,omitempty" jsonschema:"optional minimum closeout price in integer US cents"`
	PriceMax      *int   `json:"priceMax,omitempty" jsonschema:"optional maximum closeout price in integer US cents"`
	SortName      string `json:"sortName,omitempty" jsonschema:"optional sort field: domain, endTime, price, revenue, visitors, inboundLinks, registrationDate"`
	SortDirection string `json:"sortDirection,omitempty" jsonschema:"optional sort direction: asc or desc"`
	Start         *int   `json:"start,omitempty" jsonschema:"optional pagination offset (default 0)"`
	Limit         *int   `json:"limit,omitempty" jsonschema:"optional rows per page, 1-500 (default 100)"`
}

type closeoutSearchOutput struct {
	Count          int                `json:"count"`
	TotalAvailable int                `json:"totalAvailable"`
	Start          int                `json:"start"`
	Limit          int                `json:"limit"`
	Closeouts      []porkbun.Closeout `json:"closeouts"`
	Warnings       []string           `json:"warnings,omitempty"`
}

func registerCloseoutTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "porkbun_closeout_search",
		Description: "Search the expired-domain closeout inventory: expired domains offered at a fixed, " +
			"descending price. Every filter is optional. Prices are integer US cents; price is the closeout " +
			"price alone (use porkbun_closeout_get for the binding total including the renewal year). " +
			"Page with start/limit until start >= totalAvailable. Sort by registrationDate ascending to " +
			"find aged names.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in closeoutSearchInput) (*mcp.CallToolResult, *closeoutSearchOutput, error) {
		res, err := c.Closeout.Search(ctx, porkbun.CloseoutSearchInput{
			Query:         in.Query,
			TLD:           in.TLD,
			NameLength:    in.NameLength,
			AgeMin:        in.AgeMin,
			AgeMax:        in.AgeMax,
			PriceMin:      in.PriceMin,
			PriceMax:      in.PriceMax,
			SortName:      in.SortName,
			SortDirection: in.SortDirection,
			Start:         in.Start,
			Limit:         in.Limit,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, &closeoutSearchOutput{
			Count:          res.Count,
			TotalAvailable: res.TotalAvailable,
			Start:          res.Start,
			Limit:          res.Limit,
			Closeouts:      res.Closeouts,
			Warnings:       res.Warnings,
		}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "porkbun_closeout_get",
		Description: "Get a single closeout with its binding total price (closeout price plus the " +
			"registration or transfer year), availability, whether it is already at Porkbun " +
			"(localDomain), age, and registration date. Prices are integer US cents.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.CloseoutGetResult, error) {
		res, err := c.Closeout.Get(ctx, in.Domain)
		return nil, res, err
	})
}
