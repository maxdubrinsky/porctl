package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newGlueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "glue",
		Short: "Manage domain glue records (host objects)",
		Long: "Manage glue records — the host objects that let a nameserver live at a\n" +
			"subdomain of the domain it serves (e.g. ns1.example.com), by registering\n" +
			"the nameserver's IP addresses with the registry.",
	}
	cmd.AddCommand(
		a.newGlueListCmd(),
		a.newGlueSetCmd(),
		a.newGlueUpdateCmd(),
		a.newGlueDeleteCmd(),
	)
	return cmd
}

func glueTable(records []porkbun.GlueRecord) *Table {
	t := &Table{Columns: []string{"HOST", "IPV4", "IPV6"}}
	for _, g := range records {
		t.AddRow(g.Host, strings.Join(g.V4, ", "), strings.Join(g.V6, ", "))
	}
	return t
}

func (a *App) newGlueListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list <domain>",
		Aliases: []string{"ls"},
		Short:   "List glue records for a domain",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl glue list example.com\n  porctl glue list example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			records, err := a.client().Domains.GetGlue(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, records, glueTable(records), "No glue records found.")
		},
	}
}

func (a *App) newGlueSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <domain> <host> <ip>...",
		Short: "Create a glue record for a host",
		Args:  cobra.MinimumNArgs(3),
		Example: "  porctl glue set example.com ns1 1.2.3.4\n" +
			"  porctl glue set example.com ns1 1.2.3.4 2001:db8::1",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, host, ips := args[0], args[1], args[2:]
			warnings, err := a.client().Domains.CreateGlue(cmd.Context(), domain, host, ips)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Created glue record %s.%s (%d)", host, domain, len(ips)),
				withWarnings(map[string]any{"status": "success", "domain": domain, "host": host, "ips": ips}, warnings))
		},
	}
}

func (a *App) newGlueUpdateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update <domain> <host> <ip>...",
		Short: "Replace the IP addresses of a glue record",
		Args:  cobra.MinimumNArgs(3),
		Example: "  porctl glue update example.com ns1 5.6.7.8\n" +
			"  porctl glue update example.com ns1 5.6.7.8 2001:db8::2",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, host, ips := args[0], args[1], args[2:]
			warnings, err := a.client().Domains.UpdateGlue(cmd.Context(), domain, host, ips)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Updated glue record %s.%s (%d)", host, domain, len(ips)),
				withWarnings(map[string]any{"status": "success", "domain": domain, "host": host, "ips": ips}, warnings))
		},
	}
}

func (a *App) newGlueDeleteCmd() *cobra.Command {
	var yes bool
	c := &cobra.Command{
		Use:     "delete <domain> <host>",
		Aliases: []string{"rm"},
		Short:   "Delete a glue record",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, host := args[0], args[1]
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to delete without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Delete glue record %s.%s?", host, domain))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			warnings, err := a.client().Domains.DeleteGlue(cmd.Context(), domain, host)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Deleted glue record %s.%s", host, domain),
				withWarnings(map[string]any{"status": "success", "domain": domain, "host": host}, warnings))
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
