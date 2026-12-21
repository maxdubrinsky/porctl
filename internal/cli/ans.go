package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newANSCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ans",
		Short: "Manage AI agents and the agent naming service",
	}
	registerMutating(
		"ans advance",
		"ans register",
		"ans revoke",
		"ans enable-dnssec",
		"ans rotate-identity",
	)
	cmd.AddCommand(
		a.newANSListCmd(),
		a.newANSGetCmd(),
		a.newANSCheckCmd(),
		a.newANSCertificatesCmd(),
		a.newANSSearchCmd(),
		a.newANSVerifyHostCmd(),
		a.newANSVerifyArtifactCmd(),
		a.newANSVerifyManifestCmd(),
		a.newANSRegisterCmd(),
		a.newANSAdvanceCmd(),
		a.newANSRevokeCmd(),
		a.newANSEnableDNSSECCmd(),
		a.newANSRotateIdentityCmd(),
	)
	return cmd
}

func ansAgentsTable(agents []porkbun.ANSAgent) *Table {
	t := &Table{Columns: []string{"AGENT ID", "ANS NAME", "HOST", "VERSION", "STATUS", "CERT EXPIRES"}}
	for _, ag := range agents {
		expires := ag.CertExpires
		if expires == "" {
			expires = "-"
		}
		t.AddRow(ag.AgentID, ag.AnsName, ag.Host, ag.Version, ag.Status, expires)
	}
	return t
}

func ansCertsTable(certs []porkbun.ANSIdentityCertificate) *Table {
	t := &Table{Columns: []string{"FINGERPRINT", "KEY TYPE", "SIGNS WITH", "VALID FROM", "VALID TO", "NEWEST"}}
	for _, cert := range certs {
		t.AddRow(
			cert.Fingerprint,
			cert.KeyType,
			cert.SignsWith,
			cert.ValidFrom,
			cert.ValidTo,
			boolStr(cert.Newest),
		)
	}
	return t
}

func ansSearchTable(results []porkbun.ANSSearchResultItem) *Table {
	t := &Table{Columns: []string{"ANS NAME", "DISPLAY NAME", "VERSION", "TYPE", "URL", "UPDATED"}}
	for _, r := range results {
		t.AddRow(r.AnsName, r.DisplayName, r.Version, r.Type, r.AgentURL, r.UpdatedAt)
	}
	return t
}

func ansCheckRows(t *Table, verdict string, proofs porkbun.ANSProofs, log *porkbun.ANSLog, checks []porkbun.ANSCheck) {
	t.AddRow("verdict", verdict, "verdict", "")
	t.AddRow("identity", proofs.Identity, "proof", "")
	t.AddRow("liveness", proofs.Liveness, "proof", "")
	t.AddRow("possession", proofs.Possession, "proof", "")
	if log != nil {
		t.AddRow("log", log.Host, "log", log.Registry)
	}
	for _, c := range checks {
		detail := c.Detail
		if detail == "" {
			detail = c.Label
		}
		t.AddRow(c.ID, c.Result, c.Severity, detail)
	}
}

func ansCheckTable(res *porkbun.ANSCheckResult) *Table {
	t := &Table{Columns: []string{"CHECK", "RESULT", "SEVERITY", "DETAIL"}}
	ansCheckRows(t, res.Verdict, res.Proofs, res.Log, res.Checks)
	if res.DNSSECOffer != "" {
		t.AddRow("dnssecOffer", res.DNSSECOffer, "", "")
	}
	return t
}

func ansVerifyHostTable(res *porkbun.ANSVerifyHostResult) *Table {
	t := &Table{Columns: []string{"CHECK", "RESULT", "SEVERITY", "DETAIL"}}
	ansCheckRows(t, res.Verdict, res.Proofs, res.Log, res.Checks)
	if res.AnsName != "" {
		t.AddRow("ansName", res.AnsName, "", "")
	}
	if res.AgentID != "" {
		t.AddRow("agentId", res.AgentID, "", "")
	}
	if res.AgentStatus != "" {
		t.AddRow("agentStatus", res.AgentStatus, "", "")
	}
	if res.AgentURL != "" {
		t.AddRow("agentUrl", res.AgentURL, "", "")
	}
	if res.ExpiresAt != "" {
		t.AddRow("expiresAt", res.ExpiresAt, "", "")
	}
	for _, ep := range res.Endpoints {
		detail := ep.URL
		if detail == "" {
			detail = ep.MetadataURL
		}
		t.AddRow("endpoint", ep.Profile, ep.Protocol, detail)
	}
	for _, cert := range res.IdentityCerts {
		t.AddRow("identityCert", cert.Fingerprint, cert.Type, cert.NotAfter)
	}
	t.AddRow("checkedAt", res.CheckedAt, "cached", boolStr(res.Cached))
	return t
}

func ansVerifyArtifactTable(res *porkbun.ANSVerifyArtifactResult) *Table {
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	t.AddRow("url", res.URL)
	t.AddRow("provenance", res.Provenance)
	if res.DiscoveredVia != "" {
		t.AddRow("discoveredVia", res.DiscoveredVia)
	}
	if res.ManifestURL != "" {
		t.AddRow("manifestUrl", res.ManifestURL)
	}
	if res.SHA256 != "" {
		t.AddRow("sha256", res.SHA256)
	}
	if res.ExpectedSHA256 != "" {
		t.AddRow("expectedSha256", res.ExpectedSHA256)
	}
	if res.IdenticalTo != "" {
		t.AddRow("identicalTo", res.IdenticalTo)
	}
	t.AddRow("superseded", boolStr(res.Superseded))
	t.AddRow("pendingPublish", boolStr(res.PendingPublish))
	t.AddRow("checkedAt", res.CheckedAt)
	t.AddRow("cached", boolStr(res.Cached))
	return t
}

func ansBoolPtr(b *bool) string {
	if b == nil {
		return "unknown"
	}
	return boolStr(*b)
}

func ansVerifyManifestTable(res *porkbun.ANSVerifyManifestResult) *Table {
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	t.AddRow("authentic", boolStr(res.Authentic))
	t.AddRow("inconclusive", boolStr(res.Inconclusive))
	t.AddRow("artifactsOk", ansBoolPtr(res.ArtifactsOK))
	t.AddRow("agentLive", ansBoolPtr(res.AgentLive))
	if res.AgentStatus != "" {
		t.AddRow("agentStatus", res.AgentStatus)
	}
	if res.AgentVerdict != "" {
		t.AddRow("agentVerdict", res.AgentVerdict)
	}
	if res.SignedBy != nil {
		t.AddRow("signedBy", res.SignedBy.AnsName+" "+res.SignedBy.Fingerprint)
	}
	if res.Agent != nil {
		t.AddRow("agent", res.Agent.AnsName)
	}
	if res.ManifestSHA256 != "" {
		t.AddRow("manifestSha256", res.ManifestSHA256)
	}
	t.AddRow("superseded", boolStr(res.Superseded))
	t.AddRow("pendingPublish", boolStr(res.PendingPublish))
	for _, a := range res.Artifacts {
		t.AddRow("artifact "+a.Href, a.Result)
	}
	for _, c := range res.Checks {
		t.AddRow("check "+c.ID, c.Result)
	}
	t.AddRow("checkedAt", res.CheckedAt)
	t.AddRow("cached", boolStr(res.Cached))
	return t
}

func (a *App) newANSListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List AI agents registered from this account",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			agents, err := a.client().ANS.ListAll(cmd.Context())
			if err != nil {
				return err
			}
			return a.emit(cmd, agents, ansAgentsTable(agents), "No AI agents registered.")
		},
	}
}

func (a *App) newANSGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <agentId>",
		Short: "Show a single AI agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			agent, err := a.client().ANS.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, agent, ansAgentsTable([]porkbun.ANSAgent{*agent}), "")
		},
	}
}

func (a *App) newANSCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check <agentId>",
		Short: "Verify an agent independently from public data",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().ANS.Check(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			return a.emit(cmd, res, ansCheckTable(res), "")
		},
	}
}

func (a *App) newANSCertificatesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "certificates <agentId>",
		Short: "List an agent's identity certificates",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().ANS.Certificates(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, res, ansCertsTable(res.IdentityCertificates), "No identity certificates found.")
		},
	}
}

func (a *App) newANSSearchCmd() *cobra.Command {
	var (
		tags         []string
		capabilities []string
		pageSize     int
		pageToken    string
	)
	c := &cobra.Command{
		Use:   "search <query>",
		Short: "Search the AI agent directory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().ANS.Search(cmd.Context(), porkbun.ANSSearchInput{
				Query:        args[0],
				Tags:         tags,
				Capabilities: capabilities,
				PageSize:     pageSize,
				PageToken:    pageToken,
			})
			if err != nil {
				return err
			}
			if res.PageToken != nil && *res.PageToken != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "next page token: "+*res.PageToken)
			}
			return a.emit(cmd, res, ansSearchTable(res.Results), "No agents found.")
		},
	}
	f := c.Flags()
	f.StringArrayVar(&tags, "tag", nil, "only agents with one of these tags (repeatable)")
	f.StringArrayVar(&capabilities, "capability", nil, "only agents with one of these capabilities (repeatable)")
	f.IntVar(&pageSize, "page-size", 0, "number of results per page (1-100)")
	f.StringVar(&pageToken, "page-token", "", "page token from the previous response")
	return c
}

func (a *App) newANSVerifyHostCmd() *cobra.Command {
	var version string
	c := &cobra.Command{
		Use:   "verify-host <host>",
		Short: "Verify any agent by hostname from public data",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := a.client().ANS.VerifyHost(cmd.Context(), args[0], version)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			return a.emit(cmd, res, ansVerifyHostTable(res), "")
		},
	}
	c.Flags().StringVar(&version, "version", "", "published version to check instead of the newest one")
	return c
}

func (a *App) newANSVerifyArtifactCmd() *cobra.Command {
	var fresh bool
	c := &cobra.Command{
		Use:   "verify-artifact <url>",
		Short: "Verify who published a file at a URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := a.client().ANS.VerifyArtifact(cmd.Context(), args[0], fresh)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			return a.emit(cmd, res, ansVerifyArtifactTable(res), "")
		},
	}
	c.Flags().BoolVar(&fresh, "fresh", false, "bypass the cache and re-check now")
	return c
}

func (a *App) newANSVerifyManifestCmd() *cobra.Command {
	var (
		skipArtifacts bool
		fresh         bool
	)
	c := &cobra.Command{
		Use:   "verify-manifest <url>",
		Short: "Verify a signed agent manifest",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := porkbun.ANSVerifyManifestInput{URL: args[0], Fresh: fresh}
			if skipArtifacts {
				check := false
				in.CheckArtifacts = &check
			}
			res, err := a.client().ANS.VerifyManifest(cmd.Context(), in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			return a.emit(cmd, res, ansVerifyManifestTable(res), "")
		},
	}
	f := c.Flags()
	f.BoolVar(&skipArtifacts, "skip-artifacts", false, "do not fetch and hash the files the manifest lists")
	f.BoolVar(&fresh, "fresh", false, "bypass the cache and re-check now")
	return c
}

func (a *App) newANSRegisterCmd() *cobra.Command {
	var (
		endpointURL    string
		csrFile        string
		version        string
		protocol       string
		displayName    string
		description    string
		capabilities   []string
		metaDataURL    string
		transports     []string
		agentHost      string
		serverCertFile string
		dryRun         bool
		yes            bool
	)
	c := &cobra.Command{
		Use:   "register",
		Short: "Register an AI agent (public and permanent)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			csr, err := os.ReadFile(csrFile)
			if err != nil {
				return fmt.Errorf("read CSR file: %w", err)
			}
			in := porkbun.ANSRegisterInput{
				EndpointURL:    endpointURL,
				IdentityCSRPEM: string(csr),
				Version:        version,
				Protocol:       protocol,
				DisplayName:    displayName,
				Description:    description,
				MetaDataURL:    metaDataURL,
				AgentHost:      agentHost,
				DryRun:         dryRun,
			}
			if len(capabilities) > 0 {
				in.Capabilities = capabilities
			}
			if len(transports) > 0 {
				in.Transports = transports
			}
			if serverCertFile != "" {
				cert, err := os.ReadFile(serverCertFile)
				if err != nil {
					return fmt.Errorf("read server certificate file: %w", err)
				}
				in.ServerCertificatePEM = string(cert)
			}
			if !dryRun && !yes {
				if !isInteractive() {
					return errors.New("refusing to register without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Register AI agent at %s? This is public and permanent.", endpointURL))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().ANS.Register(cmd.Context(), in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			payload := withWarnings(map[string]any{
				"status":      "success",
				"agentId":     res.AgentID,
				"ansName":     res.AnsName,
				"agentStatus": res.AgentStatus,
				"dnsResults":  res.DNSResults,
				"dryRun":      dryRun,
			}, res.Warnings)
			human := fmt.Sprintf("Registered AI agent %s (%s): %s", res.AnsName, res.AgentID, res.AgentStatus)
			if dryRun {
				human = fmt.Sprintf("Dry run: AI agent %s (%s) would be %s", res.AnsName, res.AgentID, res.AgentStatus)
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&endpointURL, "endpoint-url", "", "https URL the agent listens on (required)")
	f.StringVar(&csrFile, "csr-file", "", "path to the identity certificate request PEM (required)")
	f.StringVar(&version, "version", "", "agent version MAJOR.MINOR.PATCH (default: 1.0.0)")
	f.StringVar(&protocol, "protocol", "", "agent protocol: MCP|A2A|HTTP-API")
	f.StringVar(&displayName, "display-name", "", "directory display name (default: agent host)")
	f.StringVar(&description, "description", "", "directory description")
	f.StringArrayVar(&capabilities, "capability", nil, `capability as "name: tag1, tag2" (repeatable)`)
	f.StringVar(&metaDataURL, "meta-data-url", "", "capability card URL")
	f.StringArrayVar(&transports, "transport", nil, "transport name (repeatable; MCP defaults to STREAMABLE-HTTP)")
	f.StringVar(&agentHost, "agent-host", "", "override the host taken from the endpoint URL")
	f.StringVar(&serverCertFile, "server-cert-file", "", "path to the server certificate chain PEM (default: what the endpoint serves)")
	f.BoolVar(&dryRun, "dry-run", false, "check the request and return what would happen without registering")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	_ = c.MarkFlagRequired("endpoint-url")
	_ = c.MarkFlagRequired("csr-file")
	return c
}

func (a *App) newANSAdvanceCmd() *cobra.Command {
	var dryRun bool
	c := &cobra.Command{
		Use:   "advance <agentId>",
		Short: "Advance an agent toward ACTIVE",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().ANS.Advance(cmd.Context(), args[0], dryRun)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			payload := withWarnings(map[string]any{
				"status":      "success",
				"agentId":     args[0],
				"agentStatus": res.AgentStatus,
				"dnsResults":  res.DNSResults,
				"dryRun":      dryRun,
			}, res.Warnings)
			human := fmt.Sprintf("Agent %s: %s", args[0], res.AgentStatus)
			if dryRun {
				human = fmt.Sprintf("Dry run: agent %s would be %s", args[0], res.AgentStatus)
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "check the request and return what would happen without advancing")
	return c
}

func (a *App) newANSRevokeCmd() *cobra.Command {
	var (
		reason   string
		comments string
		dryRun   bool
		yes      bool
	)
	c := &cobra.Command{
		Use:   "revoke <agentId>",
		Short: "Revoke an AI agent (permanent and public)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !dryRun && !yes {
				if !isInteractive() {
					return errors.New("refusing to revoke without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Revoke AI agent %s? This is permanent and public.", args[0]))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			in := porkbun.ANSRevokeInput{
				Reason:   reason,
				Comments: comments,
				DryRun:   dryRun,
				Confirm:  "revoke",
			}
			res, err := a.client().ANS.Revoke(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			payload := withWarnings(map[string]any{
				"status":           "success",
				"agentId":          args[0],
				"agentStatus":      res.AgentStatus,
				"alreadyRevoked":   res.AlreadyRevoked,
				"manualDnsCleanup": res.ManualDNSCleanup,
				"dryRun":           dryRun,
			}, res.Warnings)
			human := fmt.Sprintf("Revoked AI agent %s: %s", args[0], res.AgentStatus)
			if dryRun {
				human = fmt.Sprintf("Dry run: AI agent %s would be revoked", args[0])
			}
			if len(res.ManualDNSCleanup) > 0 {
				fmt.Fprintln(cmd.ErrOrStderr(), "delete these DNS records at your DNS host:")
				for _, rec := range res.ManualDNSCleanup {
					fmt.Fprintln(cmd.ErrOrStderr(), "  "+rec)
				}
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&reason, "reason", "", "revocation reason: CESSATION_OF_OPERATION|KEY_COMPROMISE|AFFILIATION_CHANGED|SUPERSEDED|PRIVILEGE_WITHDRAWN")
	f.StringVar(&comments, "comments", "", "up to 200 characters of context")
	f.BoolVar(&dryRun, "dry-run", false, "check the request and return what would happen without revoking")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newANSEnableDNSSECCmd() *cobra.Command {
	var dryRun, yes bool
	c := &cobra.Command{
		Use:   "enable-dnssec <agentId>",
		Short: "Turn on DNSSEC for an agent's domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !dryRun {
				ok, err := requireActionConfirm(cmd, yes, fmt.Sprintf("Turn on DNSSEC for AI agent %s? A mismatch breaks resolution for its domain.", args[0]))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			res, err := a.client().ANS.EnableDNSSEC(cmd.Context(), args[0], dryRun)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			payload := withWarnings(map[string]any{
				"status":  "success",
				"agentId": args[0],
				"domain":  res.Domain,
				"message": res.Message,
				"dryRun":  dryRun,
			}, res.Warnings)
			human := fmt.Sprintf("Enabled DNSSEC for %s", res.Domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: DNSSEC would be enabled for %s", res.Domain)
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "check the request and return what would happen without enabling DNSSEC")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newANSRotateIdentityCmd() *cobra.Command {
	var (
		csrFile string
		dryRun  bool
		yes     bool
	)
	c := &cobra.Command{
		Use:   "rotate-identity <agentId>",
		Short: "Re-issue an agent's identity certificate against a new key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !dryRun {
				ok, err := requireActionConfirm(cmd, yes, fmt.Sprintf("Re-issue the identity certificate for AI agent %s?", args[0]))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			csr, err := os.ReadFile(csrFile)
			if err != nil {
				return fmt.Errorf("read CSR file: %w", err)
			}
			res, err := a.client().ANS.RotateIdentity(cmd.Context(), args[0], porkbun.ANSRotateIdentityInput{
				IdentityCSRPEM: string(csr),
				DryRun:         dryRun,
			})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			payload := withWarnings(map[string]any{
				"status":    "success",
				"agentId":   args[0],
				"ansName":   res.AnsName,
				"csrStatus": res.CSRStatus,
				"dryRun":    dryRun,
			}, res.Warnings)
			human := fmt.Sprintf("Rotated identity for %s (%s)", res.AnsName, res.CSRStatus)
			if dryRun {
				human = fmt.Sprintf("Dry run: identity for %s would be re-issued (%s)", res.AnsName, res.CSRStatus)
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&csrFile, "csr-file", "", "path to the new identity certificate request PEM (required)")
	f.BoolVar(&dryRun, "dry-run", false, "check the request and return what would happen without rotating")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	_ = c.MarkFlagRequired("csr-file")
	return c
}
