package cli

import "github.com/spf13/cobra"

func (a *App) newDomainCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "domain",
		Aliases: []string{"domains"},
		Short:   "List and inspect domains",
	}
	cmd.AddCommand(a.newDomainListCmd(), a.newDomainCheckCmd(), a.newDomainGetCmd(), a.newDomainAutoRenewCmd())
	return cmd
}

func (a *App) newDomainListCmd() *cobra.Command {
	var labels bool
	c := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all domains in the account",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domains, err := a.client().Domains.ListAllPaged(cmd.Context(), labels)
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"DOMAIN", "STATUS", "EXPIRES", "AUTO-RENEW", "WHOIS-PRIV", "LOCK"}}
			for _, d := range domains {
				tbl.AddRow(
					d.Domain,
					d.Status,
					dateOnly(d.ExpireDate),
					boolStr(d.AutoRenew.Bool()),
					boolStr(d.WhoisPrivacy.Bool()),
					boolStr(d.SecurityLock.Bool()),
				)
			}
			return a.emit(cmd, domains, tbl, "No domains found.")
		},
	}
	c.Flags().BoolVar(&labels, "labels", false, "include domain labels")
	return c
}

func (a *App) newDomainCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check <domain>",
		Short: "Check availability and price for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Domains.Check(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			price := res.Price
			if price != "" {
				price = "$" + price
			}
			tbl := &Table{Columns: []string{"DOMAIN", "AVAILABLE", "PRICE", "TYPE"}}
			tbl.AddRow(args[0], boolStr(res.Available), price, res.Type)
			return a.emit(cmd, res, tbl, "")
		},
	}
}
