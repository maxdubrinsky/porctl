package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newForwardCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "forward",
		Aliases: []string{"forwarding"},
		Short:   "Manage domain URL forwarding",
	}
	cmd.AddCommand(
		a.newForwardListCmd(),
		a.newForwardAddCmd(),
		a.newForwardDeleteCmd(),
	)
	return cmd
}

func forwardTable(forwards []porkbun.URLForward) *Table {
	t := &Table{Columns: []string{"ID", "SUBDOMAIN", "LOCATION", "TYPE", "REDIRECT-TYPE", "INCLUDE-PATH", "WILDCARD"}}
	for _, f := range forwards {
		sub := f.Subdomain
		if sub == "" {
			sub = "@"
		}
		t.AddRow(
			f.ID,
			sub,
			f.Location,
			f.Type,
			f.RedirectType,
			boolStr(f.IncludePath.Bool()),
			boolStr(f.Wildcard.Bool()),
		)
	}
	return t
}

func (a *App) newForwardListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list <domain>",
		Aliases: []string{"ls"},
		Short:   "List URL forwards for a domain",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl forward list example.com\n  porctl forward list example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			forwards, err := a.client().Domains.GetURLForwarding(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, forwards, forwardTable(forwards), "No URL forwards found.")
		},
	}
}

func (a *App) newForwardAddCmd() *cobra.Command {
	var (
		in          porkbun.URLForwardInput
		includePath bool
		wildcard    bool
	)
	c := &cobra.Command{
		Use:   "add <domain>",
		Short: "Add a URL forward",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl forward add example.com --to https://destination.example.com\n" +
			"  porctl forward add example.com --subdomain www --to https://example.org --type permanent\n" +
			"  porctl forward add example.com --to https://example.org --include-path --wildcard",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			in.Subdomain = normalizeName(in.Subdomain)
			in.IncludePath = includePath
			in.Wildcard = wildcard
			warnings, err := a.client().Domains.AddURLForward(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Added URL forward to %s", in.Location),
				withWarnings(map[string]any{"status": "success", "domain": args[0], "location": in.Location}, warnings))
		},
	}
	f := c.Flags()
	f.StringVar(&in.Location, "to", "", "destination URL to forward to (required)")
	f.StringVarP(&in.Subdomain, "subdomain", "s", "", `subdomain to forward (default: apex); "www", "@" for apex`)
	f.StringVarP(&in.Type, "type", "t", "temporary", "redirect type: temporary|permanent|masked")
	f.StringVar(&in.RedirectType, "redirect-type", "", "exact redirect code: 301|302|307|masked (overrides --type)")
	f.BoolVar(&includePath, "include-path", false, "append the request URI path to the destination")
	f.BoolVar(&wildcard, "wildcard", false, "also forward all subdomains of the forwarded subdomain")
	_ = c.MarkFlagRequired("to")
	return c
}

func (a *App) newForwardDeleteCmd() *cobra.Command {
	var yes bool
	c := &cobra.Command{
		Use:     "delete <domain> <id>",
		Aliases: []string{"rm"},
		Short:   "Delete a URL forward by ID",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, id := args[0], args[1]
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to delete without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Delete URL forward %s on %s?", id, domain))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			warnings, err := a.client().Domains.DeleteURLForward(cmd.Context(), domain, id)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Deleted URL forward %s", id),
				withWarnings(map[string]any{"status": "success", "id": id}, warnings))
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
