package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type ansAgentInput struct {
	AgentID string `json:"agentId" jsonschema:"the agent ID (UUID)"`
}

type ansListOutput struct {
	Agents []porkbun.ANSAgent `json:"agents"`
}

type ansSearchInput struct {
	Query        string   `json:"query" jsonschema:"search words; every word must match the agent's name, description, tags or capabilities"`
	Tags         []string `json:"tags,omitempty" jsonschema:"optional tag filter; only agents with one of these tags"`
	Capabilities []string `json:"capabilities,omitempty" jsonschema:"optional capability filter; only agents with one of these capabilities"`
	PageSize     int      `json:"pageSize,omitempty" jsonschema:"number of results per page, 1 to 100 (default 20)"`
	PageToken    string   `json:"pageToken,omitempty" jsonschema:"pagination token from the previous response"`
}

type ansVerifyHostInput struct {
	Host    string `json:"host" jsonschema:"the agent's bare hostname, e.g. myagent.example.com (not its ans:// name)"`
	Version string `json:"version,omitempty" jsonschema:"optional published version to check instead of the newest advertised"`
}

type ansVerifyArtifactInput struct {
	URL   string `json:"url" jsonschema:"https URL of the published file to check"`
	Fresh bool   `json:"fresh,omitempty" jsonschema:"bypass the cache and re-check now"`
}

type ansVerifyManifestInput struct {
	URL           string `json:"url" jsonschema:"https URL of the signed manifest"`
	SkipArtifacts bool   `json:"skipArtifacts,omitempty" jsonschema:"skip fetching and hashing the files the manifest lists"`
	Fresh         bool   `json:"fresh,omitempty" jsonschema:"bypass the cache and re-check now"`
}

func registerANSTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ans_list",
		Description: "List every AI agent registered from this account, newest first.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *ansListOutput, error) {
		agents, err := c.ANS.ListAll(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &ansListOutput{Agents: agents}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ans_get",
		Description: "Get one AI agent registered from this account, with status refreshed from the registry.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ansAgentInput) (*mcp.CallToolResult, *porkbun.ANSAgent, error) {
		agent, err := c.ANS.Get(ctx, in.AgentID)
		return nil, agent, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ans_check",
		Description: "Verify an agent independently from public data, returning verdict, proofs, checks and the vouching log.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ansAgentInput) (*mcp.CallToolResult, *porkbun.ANSCheckResult, error) {
		res, err := c.ANS.Check(ctx, in.AgentID)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ans_certificates",
		Description: "Get an agent's identity certificates, including PEM, ready-to-use x5c and the identity root URL.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ansAgentInput) (*mcp.CallToolResult, *porkbun.ANSCertificatesResult, error) {
		res, err := c.ANS.Certificates(ctx, in.AgentID)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ans_search",
		Description: "Search the public AI agent directory by query, tags and capabilities.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ansSearchInput) (*mcp.CallToolResult, *porkbun.ANSSearchResult, error) {
		res, err := c.ANS.Search(ctx, porkbun.ANSSearchInput{
			Query:        in.Query,
			Tags:         in.Tags,
			Capabilities: in.Capabilities,
			PageSize:     in.PageSize,
			PageToken:    in.PageToken,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ans_verify_host",
		Description: "Verify any agent by hostname from public data, returning verdict, proofs, checks and attested identity certificates.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ansVerifyHostInput) (*mcp.CallToolResult, *porkbun.ANSVerifyHostResult, error) {
		res, err := c.ANS.VerifyHost(ctx, in.Host, in.Version)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ans_verify_artifact",
		Description: "Check whether an AI agent claims to have published a file at a URL, and whether the bytes still match.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ansVerifyArtifactInput) (*mcp.CallToolResult, *porkbun.ANSVerifyArtifactResult, error) {
		res, err := c.ANS.VerifyArtifact(ctx, in.URL, in.Fresh)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_ans_verify_manifest",
		Description: "Verify a signed agent manifest, including its artifacts and whether the signing agent is live now.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ansVerifyManifestInput) (*mcp.CallToolResult, *porkbun.ANSVerifyManifestResult, error) {
		svcIn := porkbun.ANSVerifyManifestInput{URL: in.URL, Fresh: in.Fresh}
		if in.SkipArtifacts {
			check := false
			svcIn.CheckArtifacts = &check
		}
		res, err := c.ANS.VerifyManifest(ctx, svcIn)
		return nil, res, err
	})
}
