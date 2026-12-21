package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type cloudflareRecordsOutput struct {
	Records []porkbun.CloudflareRecord `json:"records"`
}

func registerCloudflareTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_cloudflare_get_connection",
		Description: "Check whether the account has an active Cloudflare connection, and get the connect URL and next step when a human still has to authorize.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *porkbun.CloudflareConnection, error) {
		res, err := c.Cloudflare.GetConnection(ctx)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_cloudflare_inventory",
		Description: "List every domain in the account with its Cloudflare move eligibility state and reason, plus counts by state.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *porkbun.CloudflareInventory, error) {
		res, err := c.Cloudflare.Inventory(ctx)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_cloudflare_get_queue",
		Description: "List every Cloudflare move requested by the account with status, message, zone and nameservers, plus counts by status.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *porkbun.CloudflareQueue, error) {
		res, err := c.Cloudflare.GetQueue(ctx)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_cloudflare_get",
		Description: "Get the Cloudflare move status for one domain, including zone id, message and the nameservers replaced.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.CloudflareMove, error) {
		res, err := c.Cloudflare.Get(ctx, in.Domain)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_cloudflare_preview",
		Description: "Preview which DNS records a Cloudflare move would copy and which it would skip for a domain, without queueing anything.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.CloudflarePreview, error) {
		res, err := c.Cloudflare.Preview(ctx, in.Domain)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_cloudflare_get_records",
		Description: "List a domain's live DNS records at Cloudflare, including each record's proxied and proxiable state.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *cloudflareRecordsOutput, error) {
		recs, err := c.Cloudflare.GetRecords(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, &cloudflareRecordsOutput{Records: recs}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_cloudflare_get_zone",
		Description: "Get Cloudflare's live view of a domain's zone (status, paused, nameservers, activation date) and whether public nameservers have drifted.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.CloudflareZone, error) {
		res, err := c.Cloudflare.GetZone(ctx, in.Domain)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_cloudflare_get_zone_settings",
		Description: "Read the Cloudflare zone settings for a domain (ssl, always_use_https, automatic_https_rewrites, min_tls_version, development_mode, cache_level) plus warnings.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.CloudflareZoneSettings, error) {
		res, err := c.Cloudflare.GetZoneSettings(ctx, in.Domain)
		return nil, res, err
	})
}
