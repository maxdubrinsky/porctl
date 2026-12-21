package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type dnsDiffInput struct {
	Domain     string `json:"domain" jsonschema:"the domain whose restore point to compare with the live zone"`
	SnapshotID int    `json:"snapshotId" jsonschema:"the restore point id from porkbun_dns_history"`
}

type dnsPreflightInput struct {
	Domain string `json:"domain" jsonschema:"the domain to run preflight checks on"`
	Intent string `json:"intent,omitempty" jsonschema:"optional intent: general, move-nameservers, transfer-out, or enable-dnssec"`
}

func registerDNSExtrasTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_dns_history",
		Description: "List DNS restore points for a domain, newest first, with reason, source, record count, and whether each matches the live zone.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.HistoryResult, error) {
		res, err := c.DNS.History(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_dns_diff",
		Description: "Compare a DNS restore point with the live zone, listing records missing from live and records added since.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in dnsDiffInput) (*mcp.CallToolResult, *porkbun.DiffResult, error) {
		res, err := c.DNS.Diff(ctx, in.Domain, in.SnapshotID)
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_dns_preflight",
		Description: "Run read-only DNS preflight checks before moving nameservers, transferring out, or enabling DNSSEC, returning blockers, warnings, and checks.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in dnsPreflightInput) (*mcp.CallToolResult, *porkbun.PreflightResult, error) {
		res, err := c.DNS.Preflight(ctx, in.Domain, in.Intent)
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_dns_scan",
		Description: "Discover the DNS records a domain's live authoritative nameservers publish. Read-only; metered at 20 calls per hour per account.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.ScanResult, error) {
		res, err := c.DNS.Scan(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})
}
