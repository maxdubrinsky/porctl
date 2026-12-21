package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type domainCheckBulkInput struct {
	Domains []string `json:"domains" jsonschema:"domains to check, up to 25 per call"`
}

type domainRegistrationRequirementsInput struct {
	TLD string `json:"tld" jsonschema:"TLD without a leading dot, e.g. com, us, ca"`
}

type domainContactsOutput struct {
	Contacts *porkbun.DomainContacts `json:"contacts"`
}

func registerDomainExtrasTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_domain_check_bulk",
		Description: "Check availability and pricing for up to 25 domains in one call, returning per-domain results plus invalid and unresolved entries.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainCheckBulkInput) (*mcp.CallToolResult, *porkbun.BulkCheckResult, error) {
		res, err := c.Domains.CheckBulk(ctx, in.Domains)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_domain_get_contacts",
		Description: "Get the registrant, admin, tech, and billing contacts for a domain.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *domainContactsOutput, error) {
		contacts, err := c.Domains.GetContacts(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, &domainContactsOutput{Contacts: contacts}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_domain_get_registration_requirements",
		Description: "Get machine-readable registration requirements, including the create request JSON Schema, for a TLD.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainRegistrationRequirementsInput) (*mcp.CallToolResult, *porkbun.RegistrationRequirements, error) {
		req, err := c.Domains.GetRegistrationRequirements(ctx, in.TLD)
		return nil, req, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_domain_get_transfer_setup",
		Description: "Get the DNS setup state of an in-flight inbound transfer: held status, zone readiness, record count, delegation, and next step.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.TransferSetupResult, error) {
		setup, err := c.Domains.GetTransferSetup(ctx, in.Domain)
		return nil, setup, err
	})
}
