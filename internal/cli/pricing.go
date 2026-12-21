package cli

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

func (a *App) newPricingCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "pricing [tld...]",
		Short: "Show domain pricing (registration, renewal, transfer)",
		Long: "Show Porkbun's default domain pricing. Pass one or more TLDs to filter\n" +
			"(leading dots are optional). No credentials required.",
		Example: "  porctl pricing\n  porctl pricing com io dev\n  porctl pricing .com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			tlds := make([]string, len(args))
			for i, t := range args {
				tlds[i] = strings.TrimPrefix(t, ".")
			}
			pricing, unsupported, err := a.client().Pricing.Get(cmd.Context(), tlds...)
			if err != nil {
				return err
			}
			if len(unsupported) > 0 {
				warnWarnings(cmd, []string{"unsupported TLDs: " + strings.Join(unsupported, ", ")})
			}

			keys := make([]string, 0, len(pricing))
			for k := range pricing {
				keys = append(keys, k)
			}
			sort.Strings(keys)

			tbl := &Table{Columns: []string{"TLD", "REGISTER", "RENEW", "TRANSFER"}}
			for _, k := range keys {
				p := pricing[k]
				tbl.AddRow("."+k, "$"+p.Registration, "$"+p.Renewal, "$"+p.Transfer)
			}
			return a.emit(cmd, pricing, tbl, "No pricing found.")
		},
	}
}
