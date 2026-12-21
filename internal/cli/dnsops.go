package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func restorePointsTable(rps []porkbun.RestorePoint) *Table {
	t := &Table{Columns: []string{"ID", "TAKEN", "REASON", "SOURCE", "RECORDS", "LIVE"}}
	for _, rp := range rps {
		t.AddRow(
			strconv.Itoa(rp.ID.Int()),
			rp.TakenAt,
			rp.Reason,
			rp.Source,
			strconv.Itoa(rp.RecordCount.Int()),
			boolStr(rp.MatchesLive.Bool()),
		)
	}
	return t
}

func diffTable(d *porkbun.DiffResult) *Table {
	t := &Table{Columns: []string{"CHANGE", "TYPE", "NAME", "CONTENT", "TTL", "PRIO"}}
	add := func(label string, recs []porkbun.HistoryRecord) {
		for _, r := range recs {
			prio := "-"
			if r.Prio != nil {
				prio = strconv.Itoa(r.Prio.Int())
			}
			t.AddRow(label, r.Type, r.Name, r.Content, strconv.Itoa(r.TTL.Int()), prio)
		}
	}
	add("missing", d.Missing)
	add("extra", d.Extra)
	return t
}

func preflightTable(checks []porkbun.PreflightCheck) *Table {
	t := &Table{Columns: []string{"SEVERITY", "RESULT", "CHECK", "TITLE", "DETAIL", "NEXT-ACTION"}}
	for _, c := range checks {
		result := "FAIL"
		if c.OK.Bool() {
			result = "ok"
		}
		next := c.NextAction
		if next == "" {
			next = "-"
		}
		t.AddRow(c.Severity, result, c.ID, c.Title, c.Detail, next)
	}
	return t
}

func scanTable(recs []porkbun.DNSRecordInput) *Table {
	t := &Table{Columns: []string{"TYPE", "NAME", "CONTENT", "TTL", "PRIO"}}
	for _, r := range recs {
		name := r.Name
		if name == "" {
			name = "@"
		}
		ttl := "-"
		if r.TTL != 0 {
			ttl = strconv.Itoa(r.TTL.Int())
		}
		prio := "-"
		if r.Prio != nil {
			prio = strconv.Itoa(r.Prio.Int())
		}
		t.AddRow(r.Type, name, r.Content, ttl, prio)
	}
	return t
}

func readImportRecords(path string) ([]porkbun.DNSRecordInput, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var recs []porkbun.DNSRecordInput
	if err := json.Unmarshal(b, &recs); err == nil {
		return recs, nil
	}
	var wrapped struct {
		Records []porkbun.DNSRecordInput `json:"records"`
	}
	if err := json.Unmarshal(b, &wrapped); err != nil {
		return nil, fmt.Errorf("parse %s: expected a JSON array of records or an object with a records field: %w", path, err)
	}
	if wrapped.Records == nil {
		return nil, fmt.Errorf("parse %s: object has no records field", path)
	}
	return wrapped.Records, nil
}

func (a *App) newDNSHistoryCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "history <domain>",
		Short:   "List DNS restore points for a domain",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl dns history example.com\n  porctl dns history example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().DNS.History(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, res, restorePointsTable(res.RestorePoints), "No restore points found.")
		},
	}
}

func (a *App) newDNSDiffCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "diff <domain> <snapshotId>",
		Short: "Compare a DNS restore point with the live zone",
		Args:  cobra.ExactArgs(2),
		Example: "  porctl dns diff example.com 1234\n" +
			"  porctl dns diff example.com 1234 -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			snapshotID, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid snapshot id %q: must be an integer", args[1])
			}
			res, err := a.client().DNS.Diff(cmd.Context(), args[0], snapshotID)
			if err != nil {
				return err
			}
			return a.emit(cmd, res, diffTable(res), fmt.Sprintf("Zone is in sync with restore point %d.", snapshotID))
		},
	}
}

func (a *App) newDNSPreflightCmd() *cobra.Command {
	var intent string
	c := &cobra.Command{
		Use:   "preflight <domain>",
		Short: "Check whether a DNS change will break a domain",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl dns preflight example.com\n" +
			"  porctl dns preflight example.com --intent move-nameservers\n" +
			"  porctl dns preflight example.com --intent enable-dnssec -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().DNS.Preflight(cmd.Context(), args[0], intent)
			if err != nil {
				return err
			}
			return a.emit(cmd, res, preflightTable(res.Checks), "No preflight checks ran.")
		},
	}
	c.Flags().StringVar(&intent, "intent", "", "what you are about to do: general|move-nameservers|transfer-out|enable-dnssec")
	return c
}

func (a *App) newDNSScanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "scan <domain>",
		Short: "Discover the DNS records a domain currently publishes",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl dns scan example.com\n" +
			"  porctl dns scan example.com -o json > zone.json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().DNS.Scan(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, res, scanTable(res.Records), "No records discovered.")
		},
	}
}

func (a *App) newDNSImportCmd() *cobra.Command {
	registerMutating("dns import")
	var (
		file   string
		dryRun bool
	)
	c := &cobra.Command{
		Use:   "import <domain>",
		Short: "Bulk-create DNS records for a domain",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl dns import example.com\n" +
			"  porctl dns import example.com --file records.json --dry-run\n" +
			"  porctl dns scan example.com -o json > zone.json && porctl dns import example.com --file zone.json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			in := porkbun.ImportInput{DryRun: dryRun}
			if file != "" {
				recs, err := readImportRecords(file)
				if err != nil {
					return err
				}
				if len(recs) == 0 {
					return fmt.Errorf("%s contains no records to import", file)
				}
				in.Records = recs
			}
			res, err := a.client().DNS.Import(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			payload := map[string]any{
				"status":  "success",
				"domain":  domain,
				"created": res.Created.Int(),
				"skipped": res.Skipped.Int(),
				"failed":  res.Failed.Int(),
			}
			if len(res.Failures) > 0 {
				payload["failures"] = res.Failures
			}
			if dryRun {
				payload["dryRun"] = true
			}
			human := fmt.Sprintf("Imported DNS records for %s: %d created, %d skipped, %d failed", domain, res.Created.Int(), res.Skipped.Int(), res.Failed.Int())
			if dryRun {
				human = fmt.Sprintf("Dry run for %s: %d to create, %d skipped, %d failed", domain, res.Created.Int(), res.Skipped.Int(), res.Failed.Int())
			}
			return a.success(cmd, human, withWarnings(payload, res.Warnings))
		},
	}
	f := c.Flags()
	f.StringVarP(&file, "file", "f", "", "JSON file of records (array, or an object with a records field); omit to import what a scan discovers")
	f.BoolVar(&dryRun, "dry-run", false, "report what would change without changing anything")
	return c
}

func (a *App) newDNSRestoreCmd() *cobra.Command {
	registerMutating("dns restore")
	var (
		prune  bool
		dryRun bool
		yes    bool
	)
	c := &cobra.Command{
		Use:   "restore <domain> <snapshotId>",
		Short: "Restore a DNS zone to a previous restore point",
		Args:  cobra.ExactArgs(2),
		Example: "  porctl dns restore example.com 1234 --dry-run\n" +
			"  porctl dns restore example.com 1234 --yes\n" +
			"  porctl dns restore example.com 1234 --prune --yes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			snapshotID, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid snapshot id %q: must be an integer", args[1])
			}
			if !dryRun && !yes {
				if !isInteractive() {
					return errors.New("refusing to restore without --yes (non-interactive session)")
				}
				prompt := fmt.Sprintf("Restore %s to DNS restore point %d?", domain, snapshotID)
				if prune {
					prompt = fmt.Sprintf("Restore %s to DNS restore point %d and delete records added since?", domain, snapshotID)
				}
				ok, err := confirm(cmd, prompt)
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().DNS.Restore(cmd.Context(), domain, porkbun.RestoreInput{
				SnapshotID: snapshotID,
				Prune:      prune,
				DryRun:     dryRun,
			})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			payload := map[string]any{
				"status":       "success",
				"domain":       domain,
				"restoredFrom": res.RestoredFrom.Int(),
				"restored":     res.Restored.Int(),
				"removed":      res.Removed.Int(),
			}
			if res.PreviousStateSavedAs != nil {
				payload["previousStateSavedAs"] = res.PreviousStateSavedAs.Int()
			}
			if len(res.Failed) > 0 {
				payload["failed"] = res.Failed
			}
			if dryRun {
				payload["dryRun"] = true
			}
			human := fmt.Sprintf("Restored %s to restore point %d: %d restored, %d removed", domain, snapshotID, res.Restored.Int(), res.Removed.Int())
			if res.PreviousStateSavedAs != nil {
				human += fmt.Sprintf(" (previous state saved as %d)", res.PreviousStateSavedAs.Int())
			}
			if dryRun {
				human = fmt.Sprintf("Dry run for %s against restore point %d: %d to restore, %d to remove", domain, snapshotID, res.Restored.Int(), res.Removed.Int())
			}
			return a.success(cmd, human, withWarnings(payload, res.Warnings))
		},
	}
	f := c.Flags()
	f.BoolVar(&prune, "prune", false, "also delete live records that are not in the restore point")
	f.BoolVar(&dryRun, "dry-run", false, "report what would change without changing anything")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
