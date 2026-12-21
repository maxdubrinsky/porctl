package cli

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newHostingCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hosting",
		Short: "Manage website hosting",
		Long: "Manage Porkbun website hosting: Secure Static Hosting, Cloud for WordPress,\n" +
			"and paid Link in Bio pages.",
	}
	cmd.AddCommand(
		a.newHostingPlansCmd(),
		a.newHostingGetCmd(),
		a.newHostingCreateCmd(),
		a.newHostingDeleteCmd(),
		a.newHostingAutoRenewCmd(),
		a.newHostingBackupsCmd(),
		a.newHostingCreateBackupCmd(),
		a.newHostingDeleteBackupCmd(),
		a.newHostingRestoreBackupCmd(),
		a.newHostingCreateStagingCmd(),
		a.newHostingGetStagingCmd(),
		a.newHostingDeleteStagingCmd(),
		a.newHostingResetStagingCmd(),
		a.newHostingPublishStagingCmd(),
		a.newHostingSetStagingEnvironmentCmd(),
		a.newHostingSetStagingGateCmd(),
		a.newHostingSetStagingGuardCmd(),
		a.newHostingSetPHPVersionCmd(),
		a.newHostingSetWordPressVersionCmd(),
		a.newHostingSetSearchVisibilityCmd(),
		a.newHostingReissueSSLCmd(),
		a.newHostingFilesCmd(),
		a.newHostingDeployCmd(),
		a.newHostingGetFileCmd(),
		a.newHostingMakeDirCmd(),
		a.newHostingDeleteFileCmd(),
		a.newHostingCreateWPCredentialsCmd(),
		a.newHostingWPCredentialsCmd(),
		a.newHostingDeleteWPCredentialsCmd(),
		a.newHostingWPRequestCmd(),
		a.newHostingWPUploadMediaCmd(),
		a.newHostingManifestCmd(),
		a.newHostingPublishManifestCmd(),
	)
	return cmd
}

func hostingConfirm(cmd *cobra.Command, yes bool, prompt string) (bool, error) {
	if yes {
		return true, nil
	}
	if !isInteractive() {
		return false, errors.New("refusing to continue without --yes (non-interactive session)")
	}
	ok, err := confirm(cmd, prompt)
	if err != nil {
		return false, err
	}
	if !ok {
		fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
	}
	return ok, nil
}

func hostingParseOnOff(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "on", "true", "yes":
		return true, nil
	case "off", "false", "no":
		return false, nil
	default:
		return false, fmt.Errorf("invalid setting %q: want \"on\" or \"off\"", s)
	}
}

func hostingParseJSONInto(s string, dst any) error {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(s), dst); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

func hostingParseJSONObject(s string) (map[string]any, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, fmt.Errorf("invalid JSON object: %w", err)
	}
	return m, nil
}

func hostingTable(domain string, h *porkbun.Hosting) *Table {
	if h == nil {
		return nil
	}
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	d := h.Domain
	if d == "" {
		d = domain
	}
	t.AddRow("domain", d)
	t.AddRow("product", h.Product)
	t.AddRow("status", h.Status)
	if h.Plan != "" {
		t.AddRow("plan", h.Plan)
	}
	if h.Server != "" {
		t.AddRow("server", h.Server)
	}
	t.AddRow("trial", boolStr(h.IsTrial))
	t.AddRow("auto-renew", boolStr(h.AutoRenew))
	if h.ExpireDate != "" {
		t.AddRow("expires", h.ExpireDate)
	}
	if h.PendingRetire {
		t.AddRow("pending-retire", "yes")
	}
	if wp := h.WordPress; wp != nil {
		if wp.RestURL != "" {
			t.AddRow("wp rest url", wp.RestURL)
		}
		if wp.AdminURL != "" {
			t.AddRow("wp admin url", wp.AdminURL)
		}
		if site := wp.Site; site != nil {
			if site.PHPVersion != "" {
				t.AddRow("php version", site.PHPVersion)
			}
			if len(site.AvailablePHPVersions) > 0 {
				t.AddRow("php versions", strings.Join(site.AvailablePHPVersions, ", "))
			}
			if site.WordPressVersion != "" {
				t.AddRow("wordpress version", site.WordPressVersion)
			}
			if site.SSL != nil {
				t.AddRow("ssl", boolStr(site.SSL.Issued))
			}
			if st := site.Storage; st != nil {
				t.AddRow("storage", fmt.Sprintf("%d/%d bytes (%.1f%%)", st.UsedBytes, st.QuotaBytes, st.PercentUsed))
			}
			if sv := site.SearchVisibility; sv != nil {
				t.AddRow("search visible", boolStr(sv.Visible))
			}
			if stg := site.Staging; stg != nil {
				t.AddRow("staging", fmt.Sprintf("%s (%s)", stg.URL, stg.Status))
			}
			for _, op := range site.Operations {
				t.AddRow("operation", fmt.Sprintf("%s %s %s %s", op.Type, op.Target, op.State, op.CreatedAt))
			}
		}
	}
	return t
}

func hostingStagingTable(stg *porkbun.HostingStaging) *Table {
	if stg == nil {
		return nil
	}
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	if stg.URL != "" {
		t.AddRow("url", stg.URL)
	}
	if stg.Status != "" {
		t.AddRow("status", stg.Status)
	}
	if stg.Operation != "" {
		t.AddRow("operation", stg.Operation)
	}
	if stg.OperationState != "" {
		t.AddRow("operation state", stg.OperationState)
	}
	if stg.Environment != "" {
		t.AddRow("environment", stg.Environment)
	}
	if stg.PasswordProtection != nil {
		t.AddRow("password protection", boolStr(stg.PasswordProtection.Enabled))
		if stg.PasswordProtection.Password != "" {
			t.AddRow("password", stg.PasswordProtection.Password)
		}
	}
	if stg.Outbound != nil {
		t.AddRow("block email", boolStr(stg.Outbound.BlockEmail))
		t.AddRow("block api requests", boolStr(stg.Outbound.BlockAPIRequests))
	}
	if stg.SSL != nil {
		t.AddRow("ssl", boolStr(stg.SSL.Issued))
	}
	if stg.BuiltFromBackup != nil {
		t.AddRow("backup files", stg.BuiltFromBackup.Files)
		t.AddRow("backup database", stg.BuiltFromBackup.Database)
	}
	if stg.CreatedAt != "" {
		t.AddRow("created", stg.CreatedAt)
	}
	return t
}

func (a *App) newHostingPlansCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "plans",
		Short: "List hosting plans available to buy",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			plans, err := a.client().Hosting.Plans(cmd.Context())
			if err != nil {
				return err
			}
			t := &Table{Columns: []string{"PRODUCT", "PLAN", "SKU", "INTERVAL", "PRICE", "TRIAL", "NAME"}}
			for _, p := range plans {
				price := p.PriceFormatted
				if price == "" {
					price = porkbunDollars(p.Price)
				}
				trial := "-"
				if p.TrialDays > 0 {
					trial = fmt.Sprintf("%dd", p.TrialDays)
				}
				product := p.ProductName
				if product == "" {
					product = p.Product
				}
				name := p.DisplayName
				if name == "" {
					name = p.Name
				}
				t.AddRow(product, p.Plan, p.SKU, p.Interval, price, trial, name)
			}
			return a.emit(cmd, plans, t, "No hosting plans available.")
		},
	}
}

func (a *App) newHostingGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <domain>",
		Short: "Show the hosting on a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			h, err := a.client().Hosting.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, h, hostingTable(args[0], h), "No hosting found on this domain.")
		},
	}
}

func (a *App) newHostingCreateCmd() *cobra.Command {
	registerMutating("hosting create")
	var (
		sku        string
		cost       int
		agreeTerms bool
		agreeNS    bool
		confirmDNS bool
		payWith    string
		usdcID     string
		cardID     string
		dryRun     bool
		yes        bool
	)
	c := &cobra.Command{
		Use:   "create <domain>",
		Short: "Buy a hosting plan for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !agreeTerms {
				return errors.New("pass --agree-to-terms to accept the hosting terms")
			}
			domain := args[0]
			if !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Buy hosting plan %s for %s (%s)?", sku, domain, porkbunDollars(cost)))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			in := porkbun.HostingCreateInput{
				SKU:                     sku,
				AcknowledgedCost:        cost,
				AgreeToTerms:            "yes",
				AgreeToNameserverChange: agreeNS,
				ConfirmDNSChanges:       confirmDNS,
				PayWith:                 payWith,
				USDCCheckoutID:          usdcID,
				CardPaymentID:           cardID,
				DryRun:                  dryRun,
			}
			res, err := a.client().Hosting.Create(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Bought hosting plan %s for %s", sku, domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would buy hosting plan %s for %s", sku, domain)
			}
			payload := map[string]any{
				"status":  "success",
				"domain":  domain,
				"sku":     sku,
				"orderId": res.OrderID,
				"hosting": res.Hosting,
				"charged": res.Charged,
				"cost":    res.Cost,
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&sku, "sku", "", "hosting plan SKU from `hosting plans` (required)")
	f.IntVar(&cost, "acknowledged-cost", 0, "plan price in cents from `hosting plans` (required)")
	f.BoolVar(&agreeTerms, "agree-to-terms", false, "accept the hosting terms (required)")
	f.BoolVar(&agreeNS, "agree-nameserver-change", false, "allow switching the domain to Porkbun nameservers")
	f.BoolVar(&confirmDNS, "confirm-dns-changes", false, "allow replacing existing DNS records on a subdomain")
	f.StringVar(&payWith, "pay-with", "", "payment method: usdc|card (default: account credit)")
	f.StringVar(&usdcID, "usdc-checkout-id", "", "USDC checkout ID from a prior PAYMENT_REQUIRED response")
	f.StringVar(&cardID, "card-payment-id", "", "card payment ID from a prior PAYMENT_REQUIRED response")
	f.BoolVar(&dryRun, "dry-run", false, "validate and preview without provisioning or charging")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	_ = c.MarkFlagRequired("sku")
	_ = c.MarkFlagRequired("acknowledged-cost")
	return c
}

func (a *App) newHostingDeleteCmd() *cobra.Command {
	registerMutating("hosting delete")
	var dryRun, yes bool
	c := &cobra.Command{
		Use:   "delete <domain>",
		Short: "Cancel the hosting plan on a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			if !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Cancel hosting for %s?", domain))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			warnings, err := a.client().Hosting.Delete(cmd.Context(), domain, porkbun.HostingDeleteInput{Confirm: domain, DryRun: dryRun})
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			human := fmt.Sprintf("Cancelled hosting for %s", domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would cancel hosting for %s", domain)
			}
			return a.success(cmd, human, withWarnings(map[string]any{"status": "success", "domain": domain, "dryRun": dryRun}, warnings))
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without cancelling")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newHostingAutoRenewCmd() *cobra.Command {
	registerMutating("hosting auto-renew")
	var dryRun, yes bool
	c := &cobra.Command{
		Use:   "auto-renew <domain> <on|off>",
		Short: "Turn hosting auto-renew on or off",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			enabled, err := hostingParseOnOff(args[1])
			if err != nil {
				return err
			}
			domain := args[0]
			if enabled && !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Turn on hosting auto-renew for %s? This leads to a renewal charge.", domain))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			res, err := a.client().Hosting.UpdateAutoRenew(cmd.Context(), domain, enabled, dryRun)
			if err != nil {
				return err
			}
			setting := "off"
			if enabled {
				setting = "on"
			}
			human := fmt.Sprintf("Turned hosting auto-renew %s for %s", setting, domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would turn hosting auto-renew %s for %s", setting, domain)
			}
			payload := map[string]any{
				"status":     "success",
				"domain":     domain,
				"autoRenew":  res.AutoRenew,
				"expireDate": res.ExpireDate,
				"cost":       res.Cost,
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without changing the setting")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt when enabling auto-renew")
	return c
}

func (a *App) newHostingBackupsCmd() *cobra.Command {
	var in porkbun.HostingBackupListInput
	c := &cobra.Command{
		Use:   "backups <domain>",
		Short: "List backups for a Cloud for WordPress site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Hosting.ListBackups(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			t := &Table{Columns: []string{"ID", "TYPE", "ON-DEMAND", "CREATED", "BYTES"}}
			for _, b := range res.Backups {
				size := "-"
				if b.Bytes != nil {
					size = strconv.FormatInt(*b.Bytes, 10)
				}
				t.AddRow(b.ID, b.Type, boolStr(b.OnDemand), b.CreatedAt, size)
			}
			return a.emit(cmd, res, t, "No backups found.")
		},
	}
	f := c.Flags()
	f.BoolVar(&in.Staging, "staging", false, "list backups of the staging copy instead of the live site")
	f.IntVar(&in.Limit, "limit", 0, "maximum number of backups to return (default 100, max 1000)")
	f.StringVar(&in.Type, "type", "", "filter by backup type: files|database")
	return c
}

func (a *App) newHostingCreateBackupCmd() *cobra.Command {
	registerMutating("hosting create-backup")
	var (
		in porkbun.HostingCreateBackupInput
	)
	c := &cobra.Command{
		Use:   "create-backup <domain>",
		Short: "Take an on-demand backup of a Cloud for WordPress site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Hosting.CreateBackup(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Started on-demand backup for %s", args[0])
			if in.DryRun {
				human = fmt.Sprintf("Dry run: would start on-demand backup for %s", args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "dryRun": in.DryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&in.Staging, "staging", false, "act on the staging copy instead of the live site")
	c.Flags().BoolVar(&in.DryRun, "dry-run", false, "preview without starting a backup")
	return c
}

func (a *App) newHostingDeleteBackupCmd() *cobra.Command {
	registerMutating("hosting delete-backup")
	var (
		in     porkbun.HostingDeleteBackupInput
		dryRun bool
		yes    bool
	)
	c := &cobra.Command{
		Use:   "delete-backup <domain> <id>",
		Short: "Delete an on-demand backup",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, id := args[0], args[1]
			if !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Delete backup %s on %s?", id, domain))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			in.ID = id
			in.DryRun = dryRun
			res, err := a.client().Hosting.DeleteBackup(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Deleted backup %s for %s", id, domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would delete backup %s for %s", id, domain)
			}
			payload := map[string]any{"status": "success", "domain": domain, "id": id, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.BoolVar(&in.Staging, "staging", false, "act on the staging copy instead of the live site")
	f.BoolVar(&dryRun, "dry-run", false, "preview without deleting")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newHostingRestoreBackupCmd() *cobra.Command {
	registerMutating("hosting restore-backup")
	var (
		in     porkbun.HostingRestoreBackupInput
		dryRun bool
		yes    bool
	)
	c := &cobra.Command{
		Use:   "restore-backup <domain>",
		Short: "Restore a Cloud for WordPress site from a backup pair",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			if !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Restore %s from backups %s and %s? Files and database will be replaced.", domain, in.FSID, in.DBID))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			in.DryRun = dryRun
			res, err := a.client().Hosting.RestoreBackup(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Started restoring %s from backups", domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would restore %s from backups", domain)
			}
			payload := map[string]any{
				"status":    "success",
				"domain":    domain,
				"target":    res.Target,
				"operation": res.Operation,
				"dryRun":    dryRun,
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&in.FSID, "fs-id", "", "files backup ID from `hosting backups` (required)")
	f.StringVar(&in.DBID, "db-id", "", "database backup ID from `hosting backups` (required)")
	f.BoolVar(&in.Staging, "staging", false, "restore the staging copy instead of the live site")
	f.BoolVar(&dryRun, "dry-run", false, "preview without restoring")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	_ = c.MarkFlagRequired("fs-id")
	_ = c.MarkFlagRequired("db-id")
	return c
}

func (a *App) newHostingCreateStagingCmd() *cobra.Command {
	registerMutating("hosting create-staging")
	var (
		in porkbun.HostingStagingBuildInput
	)
	c := &cobra.Command{
		Use:   "create-staging <domain>",
		Short: "Create a staging copy of a Cloud for WordPress site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Hosting.CreateStaging(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Started creating staging site for %s", args[0])
			if in.DryRun {
				human = fmt.Sprintf("Dry run: would create staging site for %s", args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "staging": res.Staging, "dryRun": in.DryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().StringVar(&in.FSID, "fs-id", "", "build from this files backup of the live site (with --db-id)")
	c.Flags().StringVar(&in.DBID, "db-id", "", "database backup to go with --fs-id")
	c.Flags().BoolVar(&in.DryRun, "dry-run", false, "preview without creating staging")
	return c
}

func (a *App) newHostingGetStagingCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get-staging <domain>",
		Short: "Show the staging site for a Cloud for WordPress domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Hosting.GetStaging(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, res, hostingStagingTable(res.Staging), "No staging site found.")
		},
	}
}

func (a *App) newHostingDeleteStagingCmd() *cobra.Command {
	registerMutating("hosting delete-staging")
	var dryRun, yes bool
	c := &cobra.Command{
		Use:   "delete-staging <domain>",
		Short: "Delete the staging site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			if !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Delete the staging site for %s?", domain))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			res, err := a.client().Hosting.DeleteStaging(cmd.Context(), domain, dryRun)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Started deleting staging site for %s", domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would delete staging site for %s", domain)
			}
			payload := map[string]any{"status": "success", "domain": domain, "operation": res.Operation, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without deleting")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newHostingResetStagingCmd() *cobra.Command {
	registerMutating("hosting reset-staging")
	var (
		in     porkbun.HostingStagingBuildInput
		dryRun bool
		yes    bool
	)
	c := &cobra.Command{
		Use:   "reset-staging <domain>",
		Short: "Rebuild the staging site from the live site or a backup pair",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			if !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Rebuild the staging site for %s? Changes on staging are lost.", domain))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			in.DryRun = dryRun
			res, err := a.client().Hosting.ResetStaging(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Started rebuilding staging site for %s", domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would rebuild staging site for %s", domain)
			}
			payload := map[string]any{"status": "success", "domain": domain, "operation": res.Operation, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&in.FSID, "fs-id", "", "build from this files backup of the live site (with --db-id)")
	f.StringVar(&in.DBID, "db-id", "", "database backup to go with --fs-id")
	f.BoolVar(&dryRun, "dry-run", false, "preview without rebuilding")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newHostingPublishStagingCmd() *cobra.Command {
	registerMutating("hosting publish-staging")
	var dryRun, yes bool
	c := &cobra.Command{
		Use:   "publish-staging <domain>",
		Short: "Publish the staging site to the live site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			if !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Publish staging to the live site for %s? The live site will be replaced.", domain))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			res, err := a.client().Hosting.PublishStaging(cmd.Context(), domain, dryRun)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Started publishing staging to live for %s", domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would publish staging to live for %s", domain)
			}
			payload := map[string]any{"status": "success", "domain": domain, "operation": res.Operation, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without publishing")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newHostingSetStagingEnvironmentCmd() *cobra.Command {
	registerMutating("hosting set-staging-environment")
	var dryRun bool
	c := &cobra.Command{
		Use:   "set-staging-environment <domain> <staging|production>",
		Short: "Set the WordPress environment type on the staging site",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			env := strings.ToLower(args[1])
			if env != "staging" && env != "production" {
				return fmt.Errorf("invalid environment %q: want staging or production", args[1])
			}
			res, err := a.client().Hosting.SetStagingEnvironment(cmd.Context(), args[0], env, dryRun)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Set staging environment to %s for %s", env, args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would set staging environment to %s for %s", env, args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "environment": env, "operation": res.Operation, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without changing")
	return c
}

func (a *App) newHostingSetStagingGateCmd() *cobra.Command {
	registerMutating("hosting set-staging-gate")
	var (
		in      porkbun.HostingStagingGateInput
		enabled bool
	)
	c := &cobra.Command{
		Use:   "set-staging-gate <domain>",
		Short: "Set staging password protection",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			f := cmd.Flags()
			if !f.Changed("enabled") && in.Password == "" {
				return errors.New("specify --enabled and/or --password")
			}
			if f.Changed("enabled") {
				in.Enabled = &enabled
			}
			res, err := a.client().Hosting.SetStagingGate(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Updated staging password protection for %s", args[0])
			if in.DryRun {
				human = fmt.Sprintf("Dry run: would update staging password protection for %s", args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "passwordProtection": res.PasswordProtection, "dryRun": in.DryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.BoolVar(&enabled, "enabled", false, "turn password protection on or off")
	f.StringVar(&in.Password, "password", "", "new staging password (4-64 characters)")
	f.BoolVar(&in.DryRun, "dry-run", false, "preview without changing")
	return c
}

func (a *App) newHostingSetStagingGuardCmd() *cobra.Command {
	registerMutating("hosting set-staging-guard")
	var (
		in               porkbun.HostingStagingGuardInput
		blockEmail       bool
		blockAPIRequests bool
	)
	c := &cobra.Command{
		Use:   "set-staging-guard <domain>",
		Short: "Block or allow outbound email and API calls from staging",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			f := cmd.Flags()
			if !f.Changed("block-email") && !f.Changed("block-api-requests") {
				return errors.New("specify --block-email and/or --block-api-requests")
			}
			if f.Changed("block-email") {
				in.BlockEmail = &blockEmail
			}
			if f.Changed("block-api-requests") {
				in.BlockAPIRequests = &blockAPIRequests
			}
			res, err := a.client().Hosting.SetStagingGuard(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Updated staging outbound guard for %s", args[0])
			if in.DryRun {
				human = fmt.Sprintf("Dry run: would update staging outbound guard for %s", args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "operation": res.Operation, "dryRun": in.DryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.BoolVar(&blockEmail, "block-email", false, "block outbound email from staging")
	f.BoolVar(&blockAPIRequests, "block-api-requests", false, "block outbound WordPress HTTP API requests from staging")
	f.BoolVar(&in.DryRun, "dry-run", false, "preview without changing")
	return c
}

func (a *App) newHostingSetPHPVersionCmd() *cobra.Command {
	registerMutating("hosting set-php-version")
	var dryRun bool
	c := &cobra.Command{
		Use:   "set-php-version <domain> <version>",
		Short: "Set the PHP version for a Cloud for WordPress site",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Hosting.SetPHPVersion(cmd.Context(), args[0], args[1], dryRun)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Set PHP version to %s for %s", args[1], args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would set PHP version to %s for %s", args[1], args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "version": args[1], "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without changing")
	return c
}

func (a *App) newHostingSetWordPressVersionCmd() *cobra.Command {
	registerMutating("hosting set-wordpress-version")
	var dryRun bool
	c := &cobra.Command{
		Use:   "set-wordpress-version <domain> <latest|previous>",
		Short: "Set the WordPress version setting",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			version := strings.ToLower(args[1])
			if version != "latest" && version != "previous" {
				return fmt.Errorf("invalid version %q: want latest or previous", args[1])
			}
			res, err := a.client().Hosting.SetWordPressVersion(cmd.Context(), args[0], version, dryRun)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Set WordPress version to %s for %s", version, args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would set WordPress version to %s for %s", version, args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "version": version, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without changing")
	return c
}

func (a *App) newHostingSetSearchVisibilityCmd() *cobra.Command {
	registerMutating("hosting set-search-visibility")
	var dryRun bool
	c := &cobra.Command{
		Use:   "set-search-visibility <domain> <on|off>",
		Short: "Show or hide the site from search engines",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			visible, err := hostingParseOnOff(args[1])
			if err != nil {
				return err
			}
			res, err := a.client().Hosting.SetSearchVisibility(cmd.Context(), args[0], visible, dryRun)
			if err != nil {
				return err
			}
			setting := "hidden"
			if visible {
				setting = "visible"
			}
			human := fmt.Sprintf("Set search visibility to %s for %s", setting, args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would set search visibility to %s for %s", setting, args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "visible": visible, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without changing")
	return c
}

func (a *App) newHostingReissueSSLCmd() *cobra.Command {
	registerMutating("hosting reissue-ssl")
	var dryRun bool
	c := &cobra.Command{
		Use:   "reissue-ssl <domain>",
		Short: "Restart SSL certificate issuance for a Cloud for WordPress site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Hosting.ReissueSSL(cmd.Context(), args[0], dryRun)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Restarted SSL issuance for %s", args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would restart SSL issuance for %s", args[0])
			}
			payload := map[string]any{"status": "success", "domain": args[0], "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "preview without restarting")
	return c
}

func (a *App) newHostingFilesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "files <domain> [path]",
		Short: "List site files for a static hosting site",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			dir := ""
			if len(args) == 2 {
				dir = args[1]
			}
			res, err := a.client().Hosting.ListFiles(cmd.Context(), args[0], dir)
			if err != nil {
				return err
			}
			t := &Table{Columns: []string{"NAME"}}
			for _, name := range res.Files {
				t.AddRow(name)
			}
			return a.emit(cmd, res, t, "No files found.")
		},
	}
}

func hostingIsText(local string, data []byte) bool {
	switch strings.ToLower(filepath.Ext(local)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".ico", ".bmp",
		".woff", ".woff2", ".ttf", ".otf", ".eot", ".pdf", ".wasm":
		return false
	}
	if !utf8.Valid(data) {
		return false
	}
	for _, b := range data {
		if b == 0 {
			return false
		}
	}
	return true
}

func hostingDeployFile(local, remote string) (porkbun.HostingDeployFile, error) {
	data, err := os.ReadFile(local)
	if err != nil {
		return porkbun.HostingDeployFile{}, err
	}
	if hostingIsText(local, data) {
		text := string(data)
		return porkbun.HostingDeployFile{Path: remote, Text: &text}, nil
	}
	content := base64.StdEncoding.EncodeToString(data)
	return porkbun.HostingDeployFile{Path: remote, Content: &content}, nil
}

func hostingCollectDeployFiles(localPaths []string, remotePath string) ([]porkbun.HostingDeployFile, error) {
	var out []porkbun.HostingDeployFile
	for _, lp := range localPaths {
		info, err := os.Stat(lp)
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			err := filepath.WalkDir(lp, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(lp, p)
				if err != nil {
					return err
				}
				remote := filepath.ToSlash(rel)
				if remotePath != "" {
					remote = path.Join(remotePath, remote)
				}
				f, err := hostingDeployFile(p, remote)
				if err != nil {
					return err
				}
				out = append(out, f)
				return nil
			})
			if err != nil {
				return nil, err
			}
			continue
		}
		remote := filepath.Base(lp)
		if remotePath != "" {
			remote = remotePath
		}
		f, err := hostingDeployFile(lp, remote)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, errors.New("no files to deploy")
	}
	return out, nil
}

func (a *App) newHostingDeployCmd() *cobra.Command {
	registerMutating("hosting deploy")
	var remotePath string
	c := &cobra.Command{
		Use:   "deploy <domain> <local-path>...",
		Short: "Upload site files to a static hosting site",
		Long: "Upload local files or directories to a Secure Static Hosting site.\n\n" +
			"Text files are sent as text; binary files are sent base64-encoded.\n" +
			"With a directory, relative paths are preserved; --remote-path sets a\n" +
			"target path for a single file or a prefix for a directory.",
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			files, err := hostingCollectDeployFiles(args[1:], remotePath)
			if err != nil {
				return err
			}
			res, err := a.client().Hosting.Deploy(cmd.Context(), domain, files)
			if err != nil {
				return err
			}
			var warnings []string
			for _, s := range res.Skipped {
				warnings = append(warnings, s.Path+": "+s.Reason)
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Deployed %d file(s) to %s", len(res.Deployed), domain),
				withWarnings(map[string]any{
					"status":   "success",
					"domain":   domain,
					"deployed": res.Deployed,
					"skipped":  res.Skipped,
				}, warnings))
		},
	}
	c.Flags().StringVar(&remotePath, "remote-path", "", "remote path for a single file, or prefix for a directory")
	return c
}

func hostingFileBytes(f porkbun.HostingFile) ([]byte, error) {
	if f.Content != "" {
		data, err := base64.StdEncoding.DecodeString(f.Content)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", f.Path, err)
		}
		return data, nil
	}
	return []byte(f.Text), nil
}

func hostingSafeJoin(dir, remotePath string) (string, error) {
	for _, part := range strings.Split(strings.ReplaceAll(remotePath, "\\", "/"), "/") {
		if part == ".." {
			return "", fmt.Errorf("unsafe remote path %q", remotePath)
		}
	}
	cleaned := strings.TrimPrefix(path.Clean("/"+remotePath), "/")
	if cleaned == "" || cleaned == "." {
		return "", fmt.Errorf("unsafe remote path %q", remotePath)
	}
	return filepath.Join(dir, filepath.FromSlash(cleaned)), nil
}

func (a *App) newHostingGetFileCmd() *cobra.Command {
	var outDir string
	c := &cobra.Command{
		Use:   "get-file <domain> <path>...",
		Short: "Read files from a static hosting site",
		Long: "Read one or more files from a Secure Static Hosting site. Text files are\n" +
			"printed to stdout; binary files are noted on stderr. With --out-dir,\n" +
			"files are written under that directory instead.",
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			paths := args[1:]
			in := porkbun.HostingGetFileInput{}
			if len(paths) == 1 {
				in.Path = paths[0]
			} else {
				in.Paths = paths
			}
			files, err := a.client().Hosting.GetFile(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			if outDir != "" {
				var written []string
				var warnings []string
				for _, f := range files {
					if f.Error != "" {
						warnings = append(warnings, f.Path+": "+f.Error)
						continue
					}
					data, err := hostingFileBytes(f)
					if err != nil {
						return err
					}
					target, err := hostingSafeJoin(outDir, f.Path)
					if err != nil {
						return err
					}
					if err := writeSecretFile(target, string(data), 0o644); err != nil {
						return err
					}
					written = append(written, f.Path)
				}
				warnWarnings(cmd, warnings)
				return a.success(cmd,
					fmt.Sprintf("Wrote %d file(s) to %s", len(written), outDir),
					withWarnings(map[string]any{"status": "success", "dir": outDir, "files": written}, warnings))
			}
			format, err := parseFormat(a.output)
			if err != nil {
				return err
			}
			if format == formatJSON {
				return renderJSON(cmd.OutOrStdout(), files)
			}
			out := cmd.OutOrStdout()
			for _, f := range files {
				if f.Error != "" {
					warnWarnings(cmd, []string{f.Path + ": " + f.Error})
					continue
				}
				if f.Text != "" || f.Content == "" {
					if len(files) > 1 {
						fmt.Fprintf(out, "==> %s <==\n", f.Path)
					}
					fmt.Fprint(out, f.Text)
					if !strings.HasSuffix(f.Text, "\n") {
						fmt.Fprintln(out)
					}
					continue
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "%s is binary (%d bytes); use --out-dir or -o json\n", f.Path, f.Size)
			}
			return nil
		},
	}
	c.Flags().StringVarP(&outDir, "out-dir", "d", "", "directory to write the fetched files into")
	return c
}

func (a *App) newHostingMakeDirCmd() *cobra.Command {
	registerMutating("hosting make-dir")
	return &cobra.Command{
		Use:   "make-dir <domain> <path>",
		Short: "Create a directory in a static hosting site",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Hosting.MakeDir(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Created directory %s on %s", args[1], args[0]),
				map[string]any{"status": "success", "domain": args[0], "path": args[1], "created": res.Created})
		},
	}
}

func (a *App) newHostingDeleteFileCmd() *cobra.Command {
	registerMutating("hosting delete-file")
	var (
		in  porkbun.HostingDeleteFileInput
		yes bool
	)
	c := &cobra.Command{
		Use:   "delete-file <domain> <path>",
		Short: "Delete a file or directory from a static hosting site",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, remote := args[0], args[1]
			ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Delete %s from %s?", remote, domain))
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
			in.Path = remote
			res, err := a.client().Hosting.DeleteFile(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Deleted %s from %s", remote, domain)
			if res.AlreadyAbsent {
				human = fmt.Sprintf("Path %s was already absent on %s", remote, domain)
			}
			return a.success(cmd, human, map[string]any{
				"status":        "success",
				"domain":        domain,
				"path":          remote,
				"deleted":       res.Deleted,
				"alreadyAbsent": res.AlreadyAbsent,
			})
		},
	}
	c.Flags().BoolVar(&in.Recursive, "recursive", false, "delete a directory and everything inside it")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newHostingCreateWPCredentialsCmd() *cobra.Command {
	registerMutating("hosting create-wp-credentials")
	var in porkbun.HostingWPCredentialsCreateInput
	var yes bool
	c := &cobra.Command{
		Use:   "create-wp-credentials <domain>",
		Short: "Mint a WordPress application password",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !in.DryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Mint a WordPress application password (role=%s) on %s?", in.Role, args[0]))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			res, err := a.client().Hosting.CreateWPCredentials(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Created WordPress credentials for %s", args[0])
			if in.DryRun {
				human = fmt.Sprintf("Dry run: would create WordPress credentials for %s", args[0])
			} else if cr := res.Credentials; cr != nil {
				human = fmt.Sprintf("Created WordPress credentials for %s: user=%s role=%s password=%s restUrl=%s",
					args[0], cr.Username, cr.Role, cr.ApplicationPassword, cr.RestURL)
			}
			payload := map[string]any{"status": "success", "domain": args[0], "credentials": res.Credentials, "dryRun": in.DryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&in.Role, "role", "editor", "WordPress role: editor|administrator")
	f.StringVar(&in.Name, "name", "", "label shown in wp-admin (up to 40 characters)")
	f.BoolVar(&in.AcknowledgeFullAccess, "acknowledge-full-access", false, "confirm full site control when using role=administrator")
	f.BoolVar(&in.DryRun, "dry-run", false, "validate without creating anything")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newHostingWPCredentialsCmd() *cobra.Command {
	var wpUser string
	c := &cobra.Command{
		Use:     "wp-credentials <domain>",
		Aliases: []string{"wp-creds"},
		Short:   "List WordPress application passwords (metadata only)",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Hosting.GetWPCredentials(cmd.Context(), args[0], wpUser)
			if err != nil {
				return err
			}
			t := &Table{Columns: []string{"UUID", "WP-USER", "NAME", "CREATED", "LAST-USED"}}
			for _, cr := range res.Credentials {
				t.AddRow(cr.UUID, cr.WPUser, cr.Name, cr.Created, cr.LastUsed)
			}
			return a.emit(cmd, res, t, "No WordPress application passwords found.")
		},
	}
	c.Flags().StringVar(&wpUser, "wp-user", "", "limit to one WordPress user (default: agent user and administrators)")
	return c
}

func (a *App) newHostingDeleteWPCredentialsCmd() *cobra.Command {
	registerMutating("hosting delete-wp-credentials")
	var (
		in     porkbun.HostingWPCredentialsRevokeInput
		dryRun bool
		yes    bool
	)
	c := &cobra.Command{
		Use:   "delete-wp-credentials <domain>",
		Short: "Revoke WordPress application passwords",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if in.UUID == "" && !in.All {
				return errors.New("specify --uuid or --all")
			}
			domain := args[0]
			if !dryRun {
				ok, err := hostingConfirm(cmd, yes, fmt.Sprintf("Revoke WordPress application passwords on %s?", domain))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			in.DryRun = dryRun
			res, err := a.client().Hosting.DeleteWPCredentials(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Revoked WordPress credentials on %s", domain)
			if dryRun {
				human = fmt.Sprintf("Dry run: would revoke WordPress credentials on %s", domain)
			}
			payload := map[string]any{"status": "success", "domain": domain, "revoked": res.Revoked, "wpUsers": res.WPUsers, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&in.UUID, "uuid", "", "application password UUID to revoke")
	f.BoolVar(&in.All, "all", false, "revoke every application password for the covered users")
	f.StringVar(&in.WPUser, "wp-user", "", "limit to one WordPress user")
	f.BoolVar(&dryRun, "dry-run", false, "preview without revoking")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newHostingWPRequestCmd() *cobra.Command {
	registerMutating("hosting wp-request")
	var (
		method                string
		queryJSON             string
		bodyJSON              string
		bodyFile              string
		embed                 bool
		asAdministrator       bool
		acknowledgeFullAccess bool
		dryRun                bool
		wpYes                 bool
	)
	c := &cobra.Command{
		Use:   "wp-request <domain> <path>",
		Short: "Run one WordPress REST API call inside a Cloud for WordPress site",
		Long: "Run a single WordPress REST API call in-process on a Cloud for WordPress\n" +
			"site. Path is the REST route without /wp-json, e.g. /wp/v2/pages/12.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if bodyJSON != "" && bodyFile != "" {
				return errors.New("pass --body or --body-file, not both")
			}
			query, err := hostingParseJSONObject(queryJSON)
			if err != nil {
				return err
			}
			rawBody := bodyJSON
			if bodyFile != "" {
				data, err := os.ReadFile(bodyFile)
				if err != nil {
					return err
				}
				rawBody = string(data)
			}
			body, err := hostingParseJSONObject(rawBody)
			if err != nil {
				return err
			}
			in := porkbun.HostingWPRequestInput{
				Method:                strings.ToUpper(strings.TrimSpace(method)),
				Path:                  args[1],
				Query:                 query,
				Body:                  body,
				Embed:                 embed,
				AsAdministrator:       asAdministrator,
				AcknowledgeFullAccess: acknowledgeFullAccess,
				DryRun:                dryRun,
			}
			if in.Method != "GET" && !dryRun {
				ok, err := hostingConfirm(cmd, wpYes, fmt.Sprintf("Send %s %s to %s?", in.Method, in.Path, args[0]))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			res, err := a.client().Hosting.WPRequest(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			format, err := parseFormat(a.output)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if format == formatJSON {
				return renderJSON(out, res)
			}
			if res.ActsAs != "" {
				fmt.Fprintf(cmd.ErrOrStderr(), "HTTP %d (as %s)\n", res.HTTPStatus, res.ActsAs)
			} else {
				fmt.Fprintf(cmd.ErrOrStderr(), "HTTP %d\n", res.HTTPStatus)
			}
			if res.Total > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "total %d, pages %d\n", res.Total, res.TotalPages)
			}
			if res.Data != nil {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				enc.SetEscapeHTML(false)
				return enc.Encode(res.Data)
			}
			if res.Message != "" {
				fmt.Fprintln(out, res.Message)
			}
			return nil
		},
	}
	f := c.Flags()
	f.StringVarP(&method, "method", "X", "GET", "HTTP method: GET|POST|PUT|PATCH|DELETE")
	f.StringVar(&queryJSON, "query", "", "query parameters as a JSON object")
	f.StringVar(&bodyJSON, "body", "", "JSON request body as a JSON object")
	f.StringVar(&bodyFile, "body-file", "", "path to a JSON file to send as the request body")
	f.BoolVar(&embed, "embed", false, "include linked resources (_embed)")
	f.BoolVar(&asAdministrator, "as-administrator", false, "act as a site administrator instead of the agent editor")
	f.BoolVar(&acknowledgeFullAccess, "acknowledge-full-access", false, "confirm administrator-level access")
	f.BoolVar(&dryRun, "dry-run", false, "validate a write without applying it")
	f.BoolVarP(&wpYes, "yes", "y", false, "skip the confirmation prompt for non-GET requests")
	return c
}

func (a *App) newHostingWPUploadMediaCmd() *cobra.Command {
	registerMutating("hosting wp-upload-media")
	var (
		in                    porkbun.HostingWPMediaInput
		uploadURL             string
		filename              string
		title                 string
		altText               string
		caption               string
		postID                int
		asAdministrator       bool
		acknowledgeFullAccess bool
		dryRun                bool
	)
	c := &cobra.Command{
		Use:   "wp-upload-media <domain> [file]",
		Short: "Add an image or file to a WordPress site's media library",
		Long: "Upload a local file (sent base64-encoded) or a public --url to a\n" +
			"Cloud for WordPress site's media library.",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if len(args) == 2 && uploadURL != "" {
				return errors.New("pass a local file or --url, not both")
			}
			in = porkbun.HostingWPMediaInput{
				URL:                   uploadURL,
				Filename:              filename,
				Title:                 title,
				AltText:               altText,
				Caption:               caption,
				PostID:                postID,
				AsAdministrator:       asAdministrator,
				AcknowledgeFullAccess: acknowledgeFullAccess,
				DryRun:                dryRun,
			}
			if len(args) == 2 {
				data, err := os.ReadFile(args[1])
				if err != nil {
					return err
				}
				in.Data = base64.StdEncoding.EncodeToString(data)
				if in.Filename == "" {
					in.Filename = filepath.Base(args[1])
				}
			} else if uploadURL == "" {
				return errors.New("provide a local file or --url")
			}
			res, err := a.client().Hosting.WPUploadMedia(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Uploaded media to %s", args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would upload media to %s", args[0])
			} else if m := res.Media; m != nil {
				human = fmt.Sprintf("Uploaded media %d to %s: %s", m.ID, args[0], m.URL)
			}
			payload := map[string]any{"status": "success", "domain": args[0], "media": res.Media, "actsAs": res.ActsAs, "dryRun": dryRun}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&uploadURL, "url", "", "public https URL of the file (applies to the site's WordPress)")
	f.StringVar(&filename, "filename", "", "file name with extension to use with a local file")
	f.StringVar(&title, "title", "", "media title")
	f.StringVar(&altText, "alt-text", "", "media alt text")
	f.StringVar(&caption, "caption", "", "media caption")
	f.IntVar(&postID, "post-id", 0, "attach the media to this post or page ID")
	f.BoolVar(&asAdministrator, "as-administrator", false, "act as a site administrator instead of the agent editor")
	f.BoolVar(&acknowledgeFullAccess, "acknowledge-full-access", false, "confirm administrator-level access")
	f.BoolVar(&dryRun, "dry-run", false, "validate without uploading")
	return c
}

func hostingManifestTable(res *porkbun.HostingManifestResult) *Table {
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	t.AddRow("domain", res.Domain)
	if res.AnsName != "" {
		t.AddRow("ans-name", res.AnsName)
	}
	t.AddRow("manifest-id", res.ManifestID)
	if res.ManifestPath != "" {
		t.AddRow("manifest-path", res.ManifestPath)
	}
	if res.SignWith != nil {
		t.AddRow("sign-algorithm", res.SignWith.Alg)
		t.AddRow("sign-key-type", res.SignWith.KeyType)
		t.AddRow("sign-fingerprint", res.SignWith.Fingerprint)
		t.AddRow("sign-valid-to", res.SignWith.ValidTo)
	}
	if res.HowToSign != "" {
		t.AddRow("how-to-sign", res.HowToSign)
	}
	if res.SigningInput != "" {
		t.AddRow("signing-input", res.SigningInput)
	}
	if res.Note != "" {
		t.AddRow("note", res.Note)
	}
	if len(res.MarkedArtifacts) > 0 {
		t.AddRow("marked-artifacts", strings.Join(res.MarkedArtifacts, ", "))
	}
	for _, u := range res.UnmarkedArtifacts {
		t.AddRow("unmarked-artifact", u.Path+": "+u.Reason)
	}
	return t
}

func (a *App) newHostingManifestCmd() *cobra.Command {
	registerMutating("hosting manifest")
	var (
		artifactsJSON string
		entityJSON    string
		policyJSON    string
		endpointsJSON string
		notes         string
		markArtifacts bool
	)
	c := &cobra.Command{
		Use:   "manifest <domain> [artifact-path...]",
		Short: "Build an agent manifest for a static site and return bytes to sign",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			in := porkbun.HostingManifestInput{Notes: notes, MarkArtifacts: markArtifacts}
			if artifactsJSON != "" {
				if len(args) > 1 {
					return errors.New("pass artifact paths or --artifacts, not both")
				}
				if err := hostingParseJSONInto(artifactsJSON, &in.Artifacts); err != nil {
					return err
				}
			} else {
				for _, p := range args[1:] {
					in.Artifacts = append(in.Artifacts, porkbun.HostingManifestArtifact{Path: p})
				}
			}
			if len(in.Artifacts) == 0 {
				return errors.New("provide at least one artifact path")
			}
			if entityJSON != "" {
				m, err := hostingParseJSONObject(entityJSON)
				if err != nil {
					return err
				}
				in.Entity = m
			}
			if policyJSON != "" {
				m, err := hostingParseJSONObject(policyJSON)
				if err != nil {
					return err
				}
				in.Policy = m
			}
			if endpointsJSON != "" {
				if err := hostingParseJSONInto(endpointsJSON, &in.Endpoints); err != nil {
					return err
				}
			}
			res, err := a.client().Hosting.Manifest(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			return a.emit(cmd, res, hostingManifestTable(res), "")
		},
	}
	f := c.Flags()
	f.StringVar(&artifactsJSON, "artifacts", "", "artifacts as a JSON array (alternative to positional paths)")
	f.StringVar(&entityJSON, "entity", "", "manifest entity as a JSON object")
	f.StringVar(&policyJSON, "policy", "", "manifest policy as a JSON object")
	f.StringVar(&endpointsJSON, "endpoints", "", "manifest endpoints as a JSON array")
	f.StringVar(&notes, "notes", "", "free-form notes for the manifest")
	f.BoolVar(&markArtifacts, "mark-artifacts", false, "write provenance markers into artifacts before hashing")
	return c
}

func (a *App) newHostingPublishManifestCmd() *cobra.Command {
	registerMutating("hosting publish-manifest")
	var (
		in            porkbun.HostingPublishManifestInput
		artifactsJSON string
		entityJSON    string
		policyJSON    string
		endpointsJSON string
	)
	c := &cobra.Command{
		Use:   "publish-manifest <domain> [artifact-path...]",
		Short: "Publish a signed agent manifest to the site",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			if artifactsJSON != "" {
				if len(args) > 1 {
					return errors.New("pass artifact paths or --artifacts, not both")
				}
				if err := hostingParseJSONInto(artifactsJSON, &in.Artifacts); err != nil {
					return err
				}
			} else {
				for _, p := range args[1:] {
					in.Artifacts = append(in.Artifacts, porkbun.HostingPublishManifestArtifact{Path: p})
				}
			}
			if entityJSON != "" {
				m, err := hostingParseJSONObject(entityJSON)
				if err != nil {
					return err
				}
				in.Entity = m
			}
			if policyJSON != "" {
				m, err := hostingParseJSONObject(policyJSON)
				if err != nil {
					return err
				}
				in.Policy = m
			}
			if endpointsJSON != "" {
				if err := hostingParseJSONInto(endpointsJSON, &in.Endpoints); err != nil {
					return err
				}
			}
			res, err := a.client().Hosting.PublishManifest(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Published agent manifest to %s", domain)
			if in.DryRun {
				human = fmt.Sprintf("Dry run: would publish agent manifest to %s", domain)
			}
			payload := map[string]any{
				"status":         "success",
				"domain":         domain,
				"manifestUrl":    res.ManifestURL,
				"verifyUrl":      res.VerifyURL,
				"manifestSha256": res.ManifestSHA256,
				"collections":    res.Collections,
				"dryRun":         in.DryRun,
			}
			if res.Note != "" {
				payload["note"] = res.Note
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&in.Signature, "signature", "", "ES256 signature over signingInput, r||s base64url (required)")
	f.StringVar(&in.ManifestID, "manifest-id", "", "manifestId returned by `hosting manifest`")
	f.StringVar(&artifactsJSON, "artifacts", "", "artifacts as a JSON array (alternative to positional paths)")
	f.StringVar(&entityJSON, "entity", "", "manifest entity as a JSON object")
	f.StringVar(&policyJSON, "policy", "", "manifest policy as a JSON object")
	f.StringVar(&endpointsJSON, "endpoints", "", "manifest endpoints as a JSON array")
	f.StringVar(&in.Notes, "notes", "", "free-form notes for the manifest")
	f.BoolVar(&in.DryRun, "dry-run", false, "preview without publishing")
	_ = c.MarkFlagRequired("signature")
	return c
}
