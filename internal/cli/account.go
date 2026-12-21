package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newAccountCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "account",
		Short: "Show account balance and API spend guards",
		Long: "Show the account's API credit balance and spend-control settings.\n\n" +
			"A key-holding agent can spend up to the available balance, and auto-topup\n" +
			"lets the account refill itself. The API cannot add funds or transfer\n" +
			"domains out, so a $0 balance with auto-topup off makes the account\n" +
			"unspendable. This command warns when that is not the case.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			c := a.client()
			balance, err := c.Balance(cmd.Context())
			if err != nil {
				return err
			}
			settings, err := c.APISettings(cmd.Context())
			if err != nil {
				return err
			}

			format, err := parseFormat(a.output)
			if err != nil {
				return err
			}
			if format == formatJSON {
				return renderJSON(cmd.OutOrStdout(), map[string]any{
					"balance":  balance,
					"settings": settings,
				})
			}

			s := settings.Settings
			tbl := &Table{Columns: []string{"FIELD", "VALUE"}}
			tbl.AddRow("balance", balance.Dollars())
			tbl.AddRow("monthly spend", porkbunDollars(settings.MonthlySpend))
			tbl.AddRow("monthly spend limit", dollarsOrText(s.MonthlySpendLimit, "no limit"))
			if l := settings.SpendLimit; l != nil {
				tbl.AddRow("enforced spend limit", dollarsOrText(l.Limit, "no cap"))
			}
			tbl.AddRow("auto-topup", boolStr(s.AutoTopup))
			tbl.AddRow("low-balance alert", dollarsOrText(s.LowBalanceAlert, "off"))
			renderTable(cmd.OutOrStdout(), tbl, "")

			warnIfSpendable(cmd, balance, s)
			return nil
		},
	}
}

// warnIfSpendable prints a prominent stderr warning when the account is not
// locked down for agent safety: a non-zero balance means a key-holding agent
// could spend up to that amount, and auto-topup means the account can refill
// itself beyond the current balance.
func warnIfSpendable(cmd *cobra.Command, balance *porkbun.AccountBalance, s porkbun.APISpendSettings) {
	if balance.IsZero() && !s.AutoTopup {
		return
	}
	err := cmd.ErrOrStderr()
	fmt.Fprintln(err, paint(styleWarn, "WARNING: this account is not locked down for agent safety."))
	if !balance.IsZero() {
		fmt.Fprintf(err, "  A key-holding agent could spend up to the balance of %s.\n", balance.Dollars())
	}
	if s.AutoTopup {
		fmt.Fprintln(err, "  Auto-topup is ENABLED: the account can refill its own credit,")
		fmt.Fprintln(err, "  so spending is not bounded by the current balance.")
	}
	fmt.Fprintln(err, "  The API cannot add funds or transfer domains out, so a $0 balance")
	fmt.Fprintln(err, "  with auto-topup off makes the account unspendable.")
}

// porkbunDollars formats an integer number of cents as a dollar string.
func porkbunDollars(cents int) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s$%d.%02d", sign, cents/100, cents%100)
}

// dollarsOrText formats a nullable cents amount as a dollar string, or returns
// the placeholder when the guard is disabled (nil).
func dollarsOrText(cents *int, ifNil string) string {
	if cents == nil {
		return ifNil
	}
	return porkbunDollars(*cents)
}
