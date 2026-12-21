package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newDNSSECCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dnssec",
		Short: "Manage registry DNSSEC records",
	}
	cmd.AddCommand(
		a.newDNSSECListCmd(),
		a.newDNSSECAddCmd(),
		a.newDNSSECDeleteCmd(),
	)
	return cmd
}

func dnssecTable(recs []porkbun.DNSSECRecord) *Table {
	t := &Table{Columns: []string{"KEYTAG", "ALG", "DIGESTTYPE", "DIGEST"}}
	for _, r := range recs {
		t.AddRow(r.KeyTag, r.Algorithm, r.DigestType, r.Digest)
	}
	return t
}

func (a *App) newDNSSECListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list <domain>",
		Aliases: []string{"ls"},
		Short:   "List registry DNSSEC records for a domain",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl dnssec list example.com\n  porctl dnssec list example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			recs, err := a.client().DNS.GetDNSSEC(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, map[string]any{"records": recs}, dnssecTable(recs), "No DNSSEC records found.")
		},
	}
}

func (a *App) newDNSSECAddCmd() *cobra.Command {
	var in porkbun.DNSSECInput
	c := &cobra.Command{
		Use:   "add <domain>",
		Short: "Add a registry DNSSEC DS record",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl dnssec add example.com --key-tag 12345 --algorithm 13 --digest-type 2 --digest ABCD1234...\n" +
			"  porctl dnssec add example.com --key-tag 12345 --algorithm 13 --digest-type 2 --digest ABCD1234... --max-sig-life 86400",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			warnings, err := a.client().DNS.CreateDNSSEC(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Added DNSSEC record (key tag %s)", in.KeyTag),
				withWarnings(map[string]any{"status": "success", "keyTag": in.KeyTag}, warnings))
		},
	}
	f := c.Flags()
	f.StringVar(&in.KeyTag, "key-tag", "", "DNSSEC key tag (required)")
	f.StringVar(&in.Algorithm, "algorithm", "", "DS algorithm number, e.g. 13 for ECDSA P-256 SHA-256 (required)")
	f.StringVar(&in.DigestType, "digest-type", "", "digest type number, e.g. 2 for SHA-256 (required)")
	f.StringVar(&in.Digest, "digest", "", "hex-encoded digest value (required)")
	f.StringVar(&in.MaxSigLife, "max-sig-life", "", "maximum signature lifetime in seconds (optional)")
	_ = c.MarkFlagRequired("key-tag")
	_ = c.MarkFlagRequired("algorithm")
	_ = c.MarkFlagRequired("digest-type")
	_ = c.MarkFlagRequired("digest")
	return c
}

func (a *App) newDNSSECDeleteCmd() *cobra.Command {
	var yes bool
	c := &cobra.Command{
		Use:     "delete <domain> <keytag>",
		Aliases: []string{"rm"},
		Short:   "Delete a registry DNSSEC record by key tag",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, keyTag := args[0], args[1]
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to delete without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Delete DNSSEC record %s on %s?", keyTag, domain))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			if err := a.client().DNS.DeleteDNSSEC(cmd.Context(), domain, keyTag); err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Deleted DNSSEC record %s", keyTag),
				map[string]any{"status": "success", "keyTag": keyTag})
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
