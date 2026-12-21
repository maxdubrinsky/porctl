package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) newNSCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ns",
		Short: "Get or set domain nameservers",
	}
	cmd.AddCommand(a.newNSGetCmd(), a.newNSSetCmd())
	return cmd
}

func (a *App) newNSGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <domain>",
		Short: "Show the domain's nameservers",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			ns, err := a.client().Domains.GetNameservers(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"NAMESERVER"}}
			for _, n := range ns {
				tbl.AddRow(n)
			}
			return a.emit(cmd, map[string]any{"ns": ns}, tbl, "No nameservers set.")
		},
	}
}

func (a *App) newNSSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "set <domain> <nameserver>...",
		Short:   "Replace the domain's nameservers",
		Args:    cobra.MinimumNArgs(2),
		Example: "  porctl ns set example.com curitiba.ns.porkbun.com fortaleza.ns.porkbun.com",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, ns := args[0], args[1:]
			warnings, err := a.client().Domains.UpdateNameservers(cmd.Context(), domain, ns)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Updated nameservers for %s (%d)", domain, len(ns)),
				withWarnings(map[string]any{"status": "success", "domain": domain, "ns": ns}, warnings))
		},
	}
}
