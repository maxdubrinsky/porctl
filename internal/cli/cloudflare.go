package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newCloudflareCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cloudflare",
		Short: "Manage Cloudflare zone moves and records",
	}
	cmd.AddCommand(
		a.newCloudflareConnectCmd(),
		a.newCloudflareDisconnectCmd(),
		a.newCloudflareGetConnectionCmd(),
		a.newCloudflareInventoryCmd(),
		a.newCloudflarePreviewCmd(),
		a.newCloudflareRetryCmd(),
		a.newCloudflareRollbackCmd(),
		a.newCloudflareGetCmd(),
		a.newCloudflareGetQueueCmd(),
		a.newCloudflareGetRecordsCmd(),
		a.newCloudflareGetZoneCmd(),
		a.newCloudflareGetZoneSettingsCmd(),
		a.newCloudflareSetZoneSettingsCmd(),
		a.newCloudflareSetProxyCmd(),
		a.newCloudflareCreateRecordCmd(),
		a.newCloudflareEditRecordCmd(),
		a.newCloudflareDeleteRecordCmd(),
	)
	return cmd
}

func cloudflareMoveTable(moves []porkbun.CloudflareMove) *Table {
	t := &Table{Columns: []string{"DOMAIN", "STATUS", "MESSAGE", "ZONE"}}
	for _, m := range moves {
		msg := m.Message
		if msg == "" {
			msg = "-"
		}
		zone := m.ZoneID
		if zone == "" {
			zone = "-"
		}
		t.AddRow(m.Domain, m.Status, msg, zone)
	}
	return t
}

func cloudflareRecordTable(recs []porkbun.CloudflareRecord) *Table {
	t := &Table{Columns: []string{"ID", "TYPE", "NAME", "CONTENT", "TTL", "PRIORITY", "PROXIED", "PROXIABLE"}}
	for _, r := range recs {
		t.AddRow(
			r.ID,
			r.Type,
			r.Name,
			r.Content,
			strconv.Itoa(r.TTL.Int()),
			strconv.Itoa(r.Priority.Int()),
			boolStr(r.Proxied.Bool()),
			boolStr(r.Proxiable.Bool()),
		)
	}
	return t
}

func (a *App) newCloudflareConnectCmd() *cobra.Command {
	registerMutating("cloudflare connect")
	var dryRun, yes bool
	c := &cobra.Command{
		Use:   "connect <domain>...",
		Short: "Queue domains to move to the connected Cloudflare account",
		Args:  cobra.MinimumNArgs(1),
		Example: "  porctl cloudflare connect example.com\n" +
			"  porctl cloudflare connect example.com example.net --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			var domains []string
			for _, arg := range args {
				for _, d := range strings.Split(arg, ",") {
					if d = strings.TrimSpace(d); d != "" {
						domains = append(domains, d)
					}
				}
			}
			if len(domains) == 0 {
				return errors.New("at least one domain is required")
			}
			if !dryRun {
				ok, err := requireActionConfirm(cmd, yes, fmt.Sprintf("Queue %d domain(s) to move to Cloudflare?", len(domains)))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			res, err := a.client().Cloudflare.Connect(cmd.Context(), porkbun.CloudflareConnectInput{
				Domains: domains,
				DryRun:  dryRun,
			})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			verb := "Queued"
			if dryRun {
				verb = "Dry run: would queue"
			}
			human := fmt.Sprintf("%s %d domain(s) (%d skipped, %d already queued)",
				verb, len(res.Queued), len(res.Skipped), len(res.AlreadyQueued))
			return a.success(cmd, human, withWarnings(map[string]any{
				"status":        "success",
				"dryRun":        dryRun,
				"queued":        res.Queued,
				"skipped":       res.Skipped,
				"alreadyQueued": res.AlreadyQueued,
				"summary":       res.Summary,
			}, res.Warnings))
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate without queueing any domains")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newCloudflareDisconnectCmd() *cobra.Command {
	registerMutating("cloudflare disconnect")
	var dryRun, yes bool
	c := &cobra.Command{
		Use:   "disconnect",
		Short: "Remove the stored Cloudflare account connection",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !yes && !dryRun {
				if !isInteractive() {
					return errors.New("refusing to disconnect without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, "Disconnect the Cloudflare account?")
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().Cloudflare.Disconnect(cmd.Context(), dryRun)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := "Disconnected Cloudflare account"
			if dryRun {
				human = "Dry run: would disconnect Cloudflare account"
			}
			return a.success(cmd, human, withWarnings(map[string]any{
				"status":       "success",
				"dryRun":       dryRun,
				"disconnected": res.Disconnected,
				"message":      res.Message,
			}, res.Warnings))
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate without disconnecting")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newCloudflareGetConnectionCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "get-connection",
		Aliases: []string{"connection"},
		Short:   "Check the Cloudflare account connection",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Cloudflare.GetConnection(cmd.Context())
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"FIELD", "VALUE"}}
			tbl.AddRow("connected", boolStr(res.Connected))
			if res.CFAccountID != "" {
				tbl.AddRow("cloudflare account id", res.CFAccountID)
			}
			if res.CFAccountName != "" {
				tbl.AddRow("cloudflare account name", res.CFAccountName)
			}
			if res.ConnectURL != "" {
				tbl.AddRow("connect url", res.ConnectURL)
			}
			if res.NextStep != "" {
				tbl.AddRow("next step", res.NextStep)
			}
			return a.emit(cmd, res, tbl, "")
		},
	}
}

func (a *App) newCloudflareInventoryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "inventory",
		Short: "List every domain with its Cloudflare move eligibility",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Cloudflare.Inventory(cmd.Context())
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"DOMAIN", "STATE", "REASON", "ZONE"}}
			for _, d := range res.Domains {
				reason := d.Reason
				if reason == "" {
					reason = "-"
				}
				zone := d.ZoneID
				if zone == "" {
					zone = "-"
				}
				tbl.AddRow(d.Domain, d.State, reason, zone)
			}
			return a.emit(cmd, res, tbl, "No domains found.")
		},
	}
}

func (a *App) newCloudflarePreviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "preview <domain>",
		Short: "Preview which DNS records a move would copy and skip",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Cloudflare.Preview(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"ACTION", "TYPE", "NAME", "CONTENT", "TTL", "PRIORITY", "REASON"}}
			add := func(action string, r porkbun.CloudflarePreviewRecord) {
				content := r.Content
				if content == "" {
					content = "-"
				}
				reason := r.Reason
				if reason == "" {
					reason = "-"
				}
				tbl.AddRow(action, r.Type, r.Name, content, strconv.Itoa(r.TTL.Int()), strconv.Itoa(r.Priority.Int()), reason)
			}
			for _, r := range res.Records {
				add("copy", r)
			}
			for _, r := range res.Skipped {
				add("skip", r)
			}
			return a.emit(cmd, res, tbl, "No records to copy.")
		},
	}
}

func (a *App) newCloudflareRetryCmd() *cobra.Command {
	registerMutating("cloudflare retry")
	var dryRun bool
	c := &cobra.Command{
		Use:   "retry <domain>",
		Short: "Re-queue a failed or skipped Cloudflare move",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			move, warnings, err := a.client().Cloudflare.Retry(cmd.Context(), args[0], dryRun)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			human := fmt.Sprintf("Retried Cloudflare move for %s", args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would retry Cloudflare move for %s", args[0])
			}
			return a.success(cmd, human, withWarnings(map[string]any{
				"status": "success",
				"dryRun": dryRun,
				"domain": args[0],
				"queue":  move,
			}, warnings))
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate without queueing")
	return c
}

func (a *App) newCloudflareRollbackCmd() *cobra.Command {
	registerMutating("cloudflare rollback")
	var dryRun, yes bool
	c := &cobra.Command{
		Use:   "rollback <domain>",
		Short: "Undo a Cloudflare move and restore Porkbun nameservers",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !dryRun {
				ok, err := requireActionConfirm(cmd, yes, fmt.Sprintf("Roll back Cloudflare move for %s and restore Porkbun nameservers?", args[0]))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			move, warnings, err := a.client().Cloudflare.Rollback(cmd.Context(), args[0], dryRun)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			human := fmt.Sprintf("Rolled back Cloudflare move for %s", args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would roll back Cloudflare move for %s", args[0])
			}
			return a.success(cmd, human, withWarnings(map[string]any{
				"status": "success",
				"dryRun": dryRun,
				"domain": args[0],
				"queue":  move,
			}, warnings))
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate without rolling back")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newCloudflareGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <domain>",
		Short: "Show the Cloudflare move status for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			move, err := a.client().Cloudflare.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, move, cloudflareMoveTable([]porkbun.CloudflareMove{*move}), "")
		},
	}
}

func (a *App) newCloudflareGetQueueCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "get-queue",
		Aliases: []string{"queue"},
		Short:   "List every Cloudflare move for the account",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Cloudflare.GetQueue(cmd.Context())
			if err != nil {
				return err
			}
			return a.emit(cmd, res, cloudflareMoveTable(res.Queue), "No Cloudflare moves found.")
		},
	}
}

func (a *App) newCloudflareGetRecordsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "get-records <domain>",
		Aliases: []string{"records"},
		Short:   "List the domain's live DNS records at Cloudflare",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			recs, err := a.client().Cloudflare.GetRecords(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, recs, cloudflareRecordTable(recs), "No Cloudflare DNS records found.")
		},
	}
}

func (a *App) newCloudflareGetZoneCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "get-zone <domain>",
		Aliases: []string{"zone"},
		Short:   "Get live zone state from Cloudflare and detect nameserver drift",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Cloudflare.GetZone(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"FIELD", "VALUE"}}
			tbl.AddRow("zone id", dash(res.Zone.ID))
			tbl.AddRow("name", dash(res.Zone.Name))
			tbl.AddRow("status", dash(res.Zone.Status))
			tbl.AddRow("paused", boolStr(res.Zone.Paused.Bool()))
			tbl.AddRow("nameservers", joinOrDash(res.Zone.Nameservers))
			tbl.AddRow("activated on", dash(res.Zone.ActivatedOn))
			tbl.AddRow("public nameservers", joinOrDash(res.PublicNameservers))
			tbl.AddRow("nameservers drifted", boolStr(res.NameserversDrifted.Bool()))
			return a.emit(cmd, res, tbl, "")
		},
	}
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func joinOrDash(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	return strings.Join(items, ", ")
}

func (a *App) newCloudflareGetZoneSettingsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "get-zone-settings <domain>",
		Aliases: []string{"zone-settings"},
		Short:   "Read the Cloudflare zone settings for a domain",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Cloudflare.GetZoneSettings(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			tbl := &Table{Columns: []string{"SETTING", "VALUE"}}
			tbl.AddRow("ssl", dash(res.SSL))
			tbl.AddRow("always_use_https", dash(res.AlwaysUseHTTPS))
			tbl.AddRow("automatic_https_rewrites", dash(res.AutomaticHTTPSRewrites))
			tbl.AddRow("min_tls_version", dash(res.MinTLSVersion))
			tbl.AddRow("development_mode", dash(res.DevelopmentMode))
			tbl.AddRow("cache_level", dash(res.CacheLevel))
			return a.emit(cmd, res, tbl, "")
		},
	}
}

func (a *App) newCloudflareSetZoneSettingsCmd() *cobra.Command {
	registerMutating("cloudflare set-zone-settings")
	var (
		ssl, alwaysHTTPS, rewrites, minTLS, devMode, cacheLevel string
		dryRun                                                  bool
	)
	c := &cobra.Command{
		Use:   "set-zone-settings <domain>",
		Short: "Change allowlisted Cloudflare zone settings",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl cloudflare set-zone-settings example.com --ssl full --always-use-https on\n" +
			"  porctl cloudflare set-zone-settings example.com --min-tls-version 1.2 --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			var in porkbun.CloudflareZoneSettingsInput
			f := cmd.Flags()
			if f.Changed("ssl") {
				in.SSL = ssl
			}
			if f.Changed("always-use-https") {
				in.AlwaysUseHTTPS = alwaysHTTPS
			}
			if f.Changed("automatic-https-rewrites") {
				in.AutomaticHTTPSRewrites = rewrites
			}
			if f.Changed("min-tls-version") {
				in.MinTLSVersion = minTLS
			}
			if f.Changed("development-mode") {
				in.DevelopmentMode = devMode
			}
			if f.Changed("cache-level") {
				in.CacheLevel = cacheLevel
			}
			if in.SSL == "" && in.AlwaysUseHTTPS == "" && in.AutomaticHTTPSRewrites == "" &&
				in.MinTLSVersion == "" && in.DevelopmentMode == "" && in.CacheLevel == "" {
				return errors.New("specify at least one zone setting to change")
			}
			in.DryRun = dryRun
			res, err := a.client().Cloudflare.SetZoneSettings(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			if len(res.Failed) > 0 {
				keys := make([]string, 0, len(res.Failed))
				for k := range res.Failed {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, k := range keys {
					fmt.Fprintf(cmd.ErrOrStderr(), "failed: %s: %s\n", k, res.Failed[k])
				}
			}
			human := fmt.Sprintf("Updated zone settings for %s", args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would update zone settings for %s", args[0])
			}
			return a.success(cmd, human, withWarnings(map[string]any{
				"status":  "success",
				"domain":  args[0],
				"dryRun":  dryRun,
				"applied": res.Applied,
				"failed":  res.Failed,
			}, res.Warnings))
		},
	}
	f := c.Flags()
	f.StringVar(&ssl, "ssl", "", "SSL mode: off|flexible|full|strict")
	f.StringVar(&alwaysHTTPS, "always-use-https", "", "on|off")
	f.StringVar(&rewrites, "automatic-https-rewrites", "", "on|off")
	f.StringVar(&minTLS, "min-tls-version", "", "1.0|1.1|1.2|1.3")
	f.StringVar(&devMode, "development-mode", "", "on|off")
	f.StringVar(&cacheLevel, "cache-level", "", "aggressive|basic|simplified")
	f.BoolVar(&dryRun, "dry-run", false, "validate without changing settings")
	return c
}

func (a *App) newCloudflareSetProxyCmd() *cobra.Command {
	registerMutating("cloudflare set-proxy")
	var (
		records []string
		dryRun  bool
	)
	c := &cobra.Command{
		Use:   "set-proxy <domain> <on|off>",
		Short: "Turn the Cloudflare proxy on or off for the domain's records",
		Args:  cobra.ExactArgs(2),
		Example: "  porctl cloudflare set-proxy example.com on\n" +
			"  porctl cloudflare set-proxy example.com on --records @,www\n" +
			"  porctl cloudflare set-proxy example.com off --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			setting := strings.ToLower(args[1])
			var enabled bool
			switch setting {
			case "on":
				enabled = true
			case "off":
				enabled = false
			default:
				return fmt.Errorf("invalid setting %q: want \"on\" or \"off\"", args[1])
			}
			res, err := a.client().Cloudflare.SetProxy(cmd.Context(), domain, porkbun.CloudflareProxyInput{
				Enabled: enabled,
				Records: records,
				DryRun:  dryRun,
			})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := fmt.Sprintf("Set Cloudflare proxy %s for %s (%d applied, %d skipped)",
				setting, domain, len(res.Applied), len(res.Skipped))
			if dryRun {
				human = fmt.Sprintf("Dry run: would set Cloudflare proxy %s for %s (%d applied, %d skipped)",
					setting, domain, len(res.Applied), len(res.Skipped))
			}
			return a.success(cmd, human, withWarnings(map[string]any{
				"status":  "success",
				"domain":  domain,
				"enabled": enabled,
				"dryRun":  dryRun,
				"applied": res.Applied,
				"skipped": res.Skipped,
			}, res.Warnings))
		},
	}
	c.Flags().StringSliceVar(&records, "records", nil, "limit to these names (@ for apex, bare labels are expanded)")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate without changing proxy state")
	return c
}

func (a *App) newCloudflareCreateRecordCmd() *cobra.Command {
	registerMutating("cloudflare create-record")
	var (
		typ, name, content, comment, dataJSON string
		ttl, priority                         int
		proxied, dryRun                       bool
	)
	c := &cobra.Command{
		Use:   "create-record <domain>",
		Short: "Create a DNS record in the domain's Cloudflare zone",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl cloudflare create-record example.com --type A --name www --content 192.0.2.1\n" +
			"  porctl cloudflare create-record example.com --type MX --name @ --content mail.example.com --priority 10",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			in := porkbun.CloudflareRecordInput{
				Type:    typ,
				Name:    name,
				Content: content,
				DryRun:  dryRun,
			}
			f := cmd.Flags()
			if f.Changed("ttl") {
				in.TTL = &ttl
			}
			if f.Changed("priority") {
				in.Priority = &priority
			}
			if f.Changed("proxied") {
				in.Proxied = &proxied
			}
			if f.Changed("comment") {
				in.Comment = &comment
			}
			if dataJSON != "" {
				if err := json.Unmarshal([]byte(dataJSON), &in.Data); err != nil {
					return fmt.Errorf("invalid --data JSON object: %w", err)
				}
			}
			res, err := a.client().Cloudflare.CreateRecord(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := fmt.Sprintf("Created Cloudflare DNS record %s (%s %s)", res.ID, res.Type, res.Name)
			if dryRun {
				human = fmt.Sprintf("Dry run: would create Cloudflare DNS record (%s %s)", res.Type, res.Name)
			}
			return a.success(cmd, human, withWarnings(map[string]any{
				"status": "success",
				"domain": args[0],
				"dryRun": dryRun,
				"record": res,
			}, res.Warnings))
		},
	}
	f := c.Flags()
	f.StringVarP(&typ, "type", "t", "", "record type (required): A, AAAA, CNAME, TXT, MX, NS, PTR or SPF; structured types use --data")
	f.StringVarP(&name, "name", "n", "", `record name: "@" for apex, a bare label (www), or a full hostname`)
	f.StringVar(&content, "content", "", "record content / value")
	f.IntVar(&ttl, "ttl", 0, "TTL in seconds (1 = automatic, otherwise 60-86400)")
	f.IntVar(&priority, "priority", 0, "priority (required for MX)")
	f.BoolVar(&proxied, "proxied", false, "enable Cloudflare proxy (A/AAAA/CNAME only)")
	f.StringVar(&comment, "comment", "", "free-text comment stored on the record")
	f.StringVar(&dataJSON, "data", "", "structured record data as a JSON object (SRV, CAA, TLSA, ...)")
	f.BoolVar(&dryRun, "dry-run", false, "validate without creating the record")
	_ = c.MarkFlagRequired("type")
	return c
}

func (a *App) newCloudflareEditRecordCmd() *cobra.Command {
	registerMutating("cloudflare edit-record")
	var (
		typ, name, content, comment, dataJSON string
		ttl, priority                         int
		proxied, dryRun                       bool
	)
	c := &cobra.Command{
		Use:   "edit-record <domain> <recordId>",
		Short: "Update a DNS record in the domain's Cloudflare zone",
		Args:  cobra.ExactArgs(2),
		Example: "  porctl cloudflare edit-record example.com 59a5742f71ceeac69b2b3510356d8672 --content 192.0.2.2\n" +
			"  porctl cloudflare edit-record example.com 59a5742f71ceeac69b2b3510356d8672 --ttl 300 --proxied",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			var in porkbun.CloudflareRecordInput
			f := cmd.Flags()
			changed := false
			if f.Changed("type") {
				in.Type = typ
				changed = true
			}
			if f.Changed("name") {
				in.Name = name
				changed = true
			}
			if f.Changed("content") {
				in.Content = content
				changed = true
			}
			if f.Changed("ttl") {
				in.TTL = &ttl
				changed = true
			}
			if f.Changed("priority") {
				in.Priority = &priority
				changed = true
			}
			if f.Changed("proxied") {
				in.Proxied = &proxied
				changed = true
			}
			if f.Changed("comment") {
				in.Comment = &comment
				changed = true
			}
			if f.Changed("data") {
				if err := json.Unmarshal([]byte(dataJSON), &in.Data); err != nil {
					return fmt.Errorf("invalid --data JSON object: %w", err)
				}
				changed = true
			}
			if !changed {
				return errors.New("specify at least one field to change")
			}
			in.DryRun = dryRun
			res, err := a.client().Cloudflare.EditRecord(cmd.Context(), args[0], args[1], in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := fmt.Sprintf("Updated Cloudflare DNS record %s", args[1])
			if dryRun {
				human = fmt.Sprintf("Dry run: would update Cloudflare DNS record %s", args[1])
			}
			payload := map[string]any{
				"status": "success",
				"domain": args[0],
				"dryRun": dryRun,
				"record": res.CloudflareRecord,
			}
			if res.Previous != nil {
				payload["previous"] = res.Previous
			}
			return a.success(cmd, human, withWarnings(payload, res.Warnings))
		},
	}
	f := c.Flags()
	f.StringVarP(&typ, "type", "t", "", "record type")
	f.StringVarP(&name, "name", "n", "", `record name: "@" for apex, a bare label (www), or a full hostname`)
	f.StringVar(&content, "content", "", "record content / value")
	f.IntVar(&ttl, "ttl", 0, "TTL in seconds (1 = automatic, otherwise 60-86400)")
	f.IntVar(&priority, "priority", 0, "priority (required for MX)")
	f.BoolVar(&proxied, "proxied", false, "enable Cloudflare proxy (A/AAAA/CNAME only)")
	f.StringVar(&comment, "comment", "", "free-text comment stored on the record")
	f.StringVar(&dataJSON, "data", "", "structured record data as a JSON object (SRV, CAA, TLSA, ...)")
	f.BoolVar(&dryRun, "dry-run", false, "validate without updating the record")
	return c
}

func (a *App) newCloudflareDeleteRecordCmd() *cobra.Command {
	registerMutating("cloudflare delete-record")
	var dryRun, yes bool
	c := &cobra.Command{
		Use:     "delete-record <domain> <recordId>",
		Aliases: []string{"rm"},
		Short:   "Delete a DNS record from the domain's Cloudflare zone",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, recordID := args[0], args[1]
			if !yes && !dryRun {
				if !isInteractive() {
					return errors.New("refusing to delete without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Delete Cloudflare DNS record %s on %s?", recordID, domain))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().Cloudflare.DeleteRecord(cmd.Context(), domain, recordID, dryRun)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := fmt.Sprintf("Deleted Cloudflare DNS record %s", recordID)
			if dryRun {
				human = fmt.Sprintf("Dry run: would delete Cloudflare DNS record %s", recordID)
			}
			return a.success(cmd, human, withWarnings(map[string]any{
				"status": "success",
				"domain": domain,
				"dryRun": dryRun,
				"record": res.CloudflareRecord,
			}, res.Warnings))
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate without deleting the record")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
