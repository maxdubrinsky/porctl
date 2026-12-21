// Package mcpserver exposes the Porkbun SDK as a Model Context Protocol server.
//
// The current surface is read-only — listing and inspecting domains, DNS,
// nameservers, pricing, and SSL bundles — so an agent cannot make changes or
// spend account credit. Mutating and credit-spending tools will be added behind
// an explicit opt-in.
package mcpserver

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

// Serve runs an MCP server over stdio until the context is cancelled or the
// client disconnects.
func Serve(ctx context.Context, client *porkbun.Client, version string) error {
	if version == "" {
		version = "dev"
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "porctl", Version: version}, nil)
	registerTools(server, client)
	return server.Run(ctx, &mcp.StdioTransport{})
}

// --- tool input/output types ---

type emptyInput struct{}

type domainInput struct {
	Domain string `json:"domain" jsonschema:"the domain name, e.g. example.com"`
}

type dnsListInput struct {
	Domain string `json:"domain" jsonschema:"the domain to list DNS records for"`
	Type   string `json:"type,omitempty" jsonschema:"optional record type filter (A, AAAA, CNAME, MX, TXT, ...)"`
	Name   string `json:"name,omitempty" jsonschema:"optional subdomain filter (e.g. www, @ for apex, *)"`
}

type dnsGetInput struct {
	Domain string `json:"domain" jsonschema:"the domain"`
	ID     string `json:"id" jsonschema:"the numeric DNS record ID"`
}

type pricingInput struct {
	TLDs []string `json:"tlds,omitempty" jsonschema:"optional TLDs to filter, without a leading dot (e.g. com, io)"`
}

type domainListInput struct {
	IncludeLabels bool `json:"includeLabels,omitempty" jsonschema:"include domain labels in the result"`
}

type dnsListOutput struct {
	Records []porkbun.Record `json:"records"`
}

type domainListOutput struct {
	Domains []porkbun.Domain `json:"domains"`
}

type nsOutput struct {
	Nameservers []string `json:"nameservers"`
}

type pricingOutput struct {
	Pricing     map[string]porkbun.TLDPricing `json:"pricing"`
	Unsupported []string                      `json:"unsupported,omitempty"`
}

// registerTools wires the read-only Porkbun operations as MCP tools.
func registerTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ping",
		Description: "Verify Porkbun API credentials and return the caller's public IP address.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *porkbun.PingResult, error) {
		res, err := c.Ping(ctx)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_pricing_get",
		Description: "Get Porkbun's default domain pricing (registration, renewal, transfer) keyed by TLD.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in pricingInput) (*mcp.CallToolResult, *pricingOutput, error) {
		pricing, unsupported, err := c.Pricing.Get(ctx, in.TLDs...)
		if err != nil {
			return nil, nil, err
		}
		return nil, &pricingOutput{Pricing: pricing, Unsupported: unsupported}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_domain_list",
		Description: "List all domains in the Porkbun account, with status, expiry, and settings.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainListInput) (*mcp.CallToolResult, *domainListOutput, error) {
		domains, err := c.Domains.ListAllPaged(ctx, in.IncludeLabels)
		if err != nil {
			return nil, nil, err
		}
		return nil, &domainListOutput{Domains: domains}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_domain_check",
		Description: "Check whether a domain is available to register, including current pricing.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.CheckResult, error) {
		res, err := c.Domains.Check(ctx, in.Domain)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ns_get",
		Description: "Get the authoritative nameservers for a domain.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *nsOutput, error) {
		ns, err := c.Domains.GetNameservers(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, &nsOutput{Nameservers: ns}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_dns_list",
		Description: "List DNS records for a domain, optionally filtered by record type and/or subdomain.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in dnsListInput) (*mcp.CallToolResult, *dnsListOutput, error) {
		recs, err := c.DNS.List(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		out := make([]porkbun.Record, 0, len(recs))
		for _, r := range recs {
			if in.Type != "" && !strings.EqualFold(r.Type, in.Type) {
				continue
			}
			if in.Name != "" && !matchName(r.Name, in.Name, in.Domain) {
				continue
			}
			out = append(out, r)
		}
		return nil, &dnsListOutput{Records: out}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_dns_get",
		Description: "Get a single DNS record by its numeric ID.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in dnsGetInput) (*mcp.CallToolResult, *porkbun.Record, error) {
		rec, err := c.DNS.Get(ctx, in.Domain, in.ID)
		return nil, rec, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ssl_retrieve",
		Description: "Retrieve the issued SSL certificate bundle (chain, private key, public key) for a domain.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.SSLBundle, error) {
		bundle, err := c.SSL.Retrieve(ctx, in.Domain)
		return nil, bundle, err
	})

	registerGlueTools(s, c)
	registerForwardingTools(s, c)
	registerDNSSECTools(s, c)
	registerDomainGetTools(s, c)
	registerAccountTools(s, c)
	registerDNSExtrasTools(s, c)
	registerDomainExtrasTools(s, c)
	registerAccountExtrasTools(s, c)
	registerWebhookTools(s, c)
	registerCloudflareTools(s, c)
	registerHostingTools(s, c)
	registerLinkInBioTools(s, c)
	registerANSTools(s, c)
	registerEmailTools(s, c)
	registerAPIKeyTools(s, c)
	registerCloseoutTools(s, c)
	registerAftermarketTools(s, c)
}

// matchName reports whether a record's fully-qualified name corresponds to the
// requested subdomain of domain ("@" and "" mean the apex).
func matchName(fqdn, sub, domain string) bool {
	sub = strings.TrimSuffix(sub, ".")
	if sub == "@" || sub == "" {
		return strings.EqualFold(fqdn, domain)
	}
	return strings.EqualFold(fqdn, sub+"."+domain)
}
