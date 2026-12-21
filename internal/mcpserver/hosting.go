package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type hostingBackupsInput struct {
	Domain  string `json:"domain" jsonschema:"the domain to list backups for"`
	Staging bool   `json:"staging,omitempty" jsonschema:"list backups of the staging copy instead of the live site"`
	Limit   int    `json:"limit,omitempty" jsonschema:"maximum number of backups to return (default 100, max 1000)"`
	Type    string `json:"type,omitempty" jsonschema:"optional backup type filter: files or database"`
}

type hostingFilesInput struct {
	Domain string `json:"domain" jsonschema:"the domain to list site files for"`
	Path   string `json:"path,omitempty" jsonschema:"optional directory path under the site root"`
}

type hostingGetFileInput struct {
	Domain string   `json:"domain" jsonschema:"the domain to read files from"`
	Path   string   `json:"path,omitempty" jsonschema:"a single file path to read"`
	Paths  []string `json:"paths,omitempty" jsonschema:"multiple file paths to read (up to 20)"`
}

type hostingWPCredentialsInput struct {
	Domain string `json:"domain" jsonschema:"the Cloud for WordPress domain"`
	WPUser string `json:"wpUser,omitempty" jsonschema:"optional WordPress user; default covers the agent user and administrators"`
}

type hostingManifestInput struct {
	Domain    string                            `json:"domain" jsonschema:"the static hosting domain"`
	Artifacts []porkbun.HostingManifestArtifact `json:"artifacts" jsonschema:"files already deployed on the site that the manifest should vouch for"`
	Notes     string                            `json:"notes,omitempty" jsonschema:"optional free-form notes for the manifest"`
}

type hostingPlansOutput struct {
	Plans []porkbun.HostingPlan `json:"plans"`
}

type hostingGetOutput struct {
	Hosting *porkbun.Hosting `json:"hosting"`
}

type hostingFilesOutput struct {
	Files []porkbun.HostingFile `json:"files"`
}

func registerHostingTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_hosting_plans",
		Description: "List hosting plans available to buy (Secure Static Hosting, Cloud for WordPress, paid Link in Bio) with SKU, price, interval, trial length, and features.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *hostingPlansOutput, error) {
		plans, err := c.Hosting.Plans(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &hostingPlansOutput{Plans: plans}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_hosting_get",
		Description: "Get the hosting on a domain: product, plan, status, trial, expiry, auto-renew, and for a live Cloud for WordPress site PHP version, WordPress version, SSL, storage, search visibility, staging, and background operations. Returns hosting: null when there is none.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *hostingGetOutput, error) {
		h, err := c.Hosting.Get(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, &hostingGetOutput{Hosting: h}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_hosting_backups",
		Description: "List backups for a Cloud for WordPress site, newest first, with optional staging, limit, and type (files or database) filters.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in hostingBackupsInput) (*mcp.CallToolResult, *porkbun.HostingBackupList, error) {
		res, err := c.Hosting.ListBackups(ctx, in.Domain, porkbun.HostingBackupListInput{
			Staging: in.Staging,
			Limit:   in.Limit,
			Type:    in.Type,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_hosting_files",
		Description: "List file and directory names in a Secure Static Hosting site, optionally under a path.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in hostingFilesInput) (*mcp.CallToolResult, *porkbun.HostingFilesResult, error) {
		res, err := c.Hosting.ListFiles(ctx, in.Domain, in.Path)
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_hosting_get_file",
		Description: "Read one or more files from a Secure Static Hosting site. Text files come back as text; binary files come back base64-encoded as content; per-file errors appear in error.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in hostingGetFileInput) (*mcp.CallToolResult, *hostingFilesOutput, error) {
		in2 := porkbun.HostingGetFileInput{Path: in.Path, Paths: in.Paths}
		files, err := c.Hosting.GetFile(ctx, in.Domain, in2)
		if err != nil {
			return nil, nil, err
		}
		return nil, &hostingFilesOutput{Files: files}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_hosting_get_staging",
		Description: "Get the staging site for a Cloud for WordPress domain: URL, status, latest operation, password protection, outbound guards, environment, and SSL.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in domainInput) (*mcp.CallToolResult, *porkbun.HostingStagingResponse, error) {
		res, err := c.Hosting.GetStaging(ctx, in.Domain)
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_hosting_get_wp_credentials",
		Description: "List WordPress application password metadata (uuid, user, name, created, last used) for a Cloud for WordPress site. Passwords themselves cannot be re-read.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in hostingWPCredentialsInput) (*mcp.CallToolResult, *porkbun.HostingWPCredentialList, error) {
		res, err := c.Hosting.GetWPCredentials(ctx, in.Domain, in.WPUser)
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_hosting_manifest",
		Description: "Build an unsigned Agent Presence Manifest for a static site's deployed artifacts. Reads the files and returns manifestId plus signingInput bytes to sign with the agent identity key; writes nothing.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in hostingManifestInput) (*mcp.CallToolResult, *porkbun.HostingManifestResult, error) {
		res, err := c.Hosting.Manifest(ctx, in.Domain, porkbun.HostingManifestInput{
			Artifacts: in.Artifacts,
			Notes:     in.Notes,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})
}
