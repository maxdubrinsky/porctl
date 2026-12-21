package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newCloseoutCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "closeout",
		Short: "Search and buy expired-domain closeouts",
	}
	cmd.AddCommand(
		a.newCloseoutSearchCmd(),
		a.newCloseoutGetCmd(),
		a.newCloseoutBuyCmd(),
	)
	return cmd
}

func dashText(p *string) string {
	if p == nil || *p == "" {
		return "-"
	}
	return *p
}

func dashInt(p *int) string {
	if p == nil {
		return "-"
	}
	return strconv.Itoa(*p)
}

func dashCents(p *int) string {
	if p == nil {
		return "-"
	}
	return porkbunDollars(*p)
}

func dashBool(p *bool) string {
	if p == nil {
		return "-"
	}
	return boolStr(*p)
}

func dashDate(p *string) string {
	if p == nil || *p == "" {
		return "-"
	}
	if i := strings.IndexByte(*p, 'T'); i > 0 {
		return (*p)[:i]
	}
	return *p
}

func firstNonZero(vals ...int) int {
	for _, v := range vals {
		if v != 0 {
			return v
		}
	}
	return 0
}

func closeoutTable(items []porkbun.Closeout) *Table {
	t := &Table{Columns: []string{"DOMAIN", "PRICE", "AGE", "REGISTERED", "ENDS"}}
	for _, it := range items {
		t.AddRow(
			it.Domain,
			porkbunDollars(it.Price),
			dashInt(it.Age),
			dashDate(it.RegistrationDate),
			dashDate(it.EndTime),
		)
	}
	return t
}

func (a *App) newCloseoutSearchCmd() *cobra.Command {
	var (
		in         porkbun.CloseoutSearchInput
		nameLength int
		ageMin     int
		ageMax     int
		priceMin   int
		priceMax   int
		start      int
		limit      int
	)
	c := &cobra.Command{
		Use:     "search",
		Aliases: []string{"list", "ls"},
		Short:   "Search expired-domain closeouts",
		Long: "Search the closeout inventory: expired domains offered at a fixed,\n" +
			"descending price. Every filter is optional; page with --start/--limit until\n" +
			"--start reaches totalAvailable.\n\n" +
			"Prices are integer US cents. The closeout price is shown alone; run\n" +
			"`porctl closeout get <domain>` for the binding total including renewal.",
		Args: cobra.NoArgs,
		Example: "  porctl closeout search --query invest --tld org\n" +
			"  porctl closeout search --age-min 10 --sort registrationDate --direction asc\n" +
			"  porctl closeout search --price-max 1000 --limit 50 -o json",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			f := cmd.Flags()
			if f.Changed("name-length") {
				in.NameLength = &nameLength
			}
			if f.Changed("age-min") {
				in.AgeMin = &ageMin
			}
			if f.Changed("age-max") {
				in.AgeMax = &ageMax
			}
			if f.Changed("price-min") {
				in.PriceMin = &priceMin
			}
			if f.Changed("price-max") {
				in.PriceMax = &priceMax
			}
			if f.Changed("start") {
				in.Start = &start
			}
			if f.Changed("limit") {
				in.Limit = &limit
			}
			res, err := a.client().Closeout.Search(cmd.Context(), in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			return a.emit(cmd, res, closeoutTable(res.Closeouts), "No closeouts found.")
		},
	}
	f := c.Flags()
	f.StringVarP(&in.Query, "query", "q", "", "keyword match on the domain name")
	f.StringVarP(&in.TLD, "tld", "t", "", "single TLD, with or without the leading dot")
	f.IntVar(&nameLength, "name-length", 0, "exact SLD character count")
	f.IntVar(&ageMin, "age-min", 0, "minimum domain age in years")
	f.IntVar(&ageMax, "age-max", 0, "maximum domain age in years")
	f.IntVar(&priceMin, "price-min", 0, "minimum closeout price in US cents")
	f.IntVar(&priceMax, "price-max", 0, "maximum closeout price in US cents")
	f.StringVar(&in.SortName, "sort", "", "sort field: domain, endTime, price, revenue, visitors, inboundLinks, registrationDate")
	f.StringVar(&in.SortDirection, "direction", "", "sort direction: asc or desc")
	f.IntVar(&start, "start", 0, "pagination offset")
	f.IntVar(&limit, "limit", 0, "rows per page (1-500, default 100)")
	return c
}

func (a *App) newCloseoutGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "get <domain>",
		Short:   "Show one closeout with its binding total price",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl closeout get example.com\n  porctl closeout get example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Closeout.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			co := res.Closeout
			tbl := &Table{Columns: []string{"FIELD", "VALUE"}}
			tbl.AddRow("domain", firstNonEmpty(co.Domain, args[0]))
			tbl.AddRow("available", boolStr(res.Available))
			tbl.AddRow("closeout price", porkbunDollars(co.Price))
			tbl.AddRow("renewal price", dashCents(co.RenewalPrice))
			tbl.AddRow("total price", dashCents(co.TotalPrice))
			tbl.AddRow("local domain", dashBool(co.LocalDomain))
			tbl.AddRow("age", dashInt(co.Age))
			tbl.AddRow("registered", dashText(co.RegistrationDate))
			tbl.AddRow("ends", dashText(co.EndTime))
			return a.emit(cmd, res, tbl, "")
		},
	}
}

func (a *App) newCloseoutBuyCmd() *cobra.Command {
	registerMutating("closeout buy")
	var (
		in   porkbun.CloseoutBuyInput
		cost int
		yes  bool
	)
	c := &cobra.Command{
		Use:   "buy <domain>",
		Short: "Buy a closeout outright",
		Long: "Buy a closeout at its current price and claim the name in one call. Spends\n" +
			"account credit, or pays with --pay-with usdc/card.\n\n" +
			"The claimed domain does not arrive immediately; claiming reserves it and\n" +
			"the provider usually releases it after a few days.",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl closeout buy example.com --yes\n  porctl closeout buy example.com --dry-run --yes\n  porctl closeout buy example.com --cost 1849 --yes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			client := a.client()
			if cmd.Flags().Changed("cost") {
				in.Cost = cost
			} else {
				q, err := client.Closeout.Get(cmd.Context(), domain)
				if err != nil {
					return err
				}
				if q.Closeout.TotalPrice == nil {
					return fmt.Errorf("closeout %s has no total price; pass --cost explicitly", domain)
				}
				in.Cost = *q.Closeout.TotalPrice
			}
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to buy without --yes (non-interactive session)")
				}
				prompt := fmt.Sprintf("Buy closeout %s for %s?", domain, porkbunDollars(in.Cost))
				if in.DryRun {
					prompt = fmt.Sprintf("Dry-run closeout purchase for %s at %s?", domain, porkbunDollars(in.Cost))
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
			res, err := client.Closeout.Buy(cmd.Context(), domain, in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			payload := map[string]any{
				"status":        "success",
				"domain":        firstNonEmpty(res.Domain, domain),
				"orderId":       res.OrderID,
				"closeoutId":    res.CloseoutID,
				"closeoutPrice": res.CloseoutPrice,
				"renewalPrice":  res.RenewalPrice,
				"totalPrice":    res.TotalPrice,
				"dryRun":        in.DryRun,
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			human := fmt.Sprintf("Claimed closeout %s (order %d) for %s", domain, res.OrderID, porkbunDollars(res.TotalPrice))
			if in.DryRun {
				human = fmt.Sprintf("Dry-run quote for %s: total %s", domain, porkbunDollars(res.TotalPrice))
			}
			return a.success(cmd, human, withWarnings(payload, res.Warnings))
		},
	}
	f := c.Flags()
	f.IntVar(&cost, "cost", 0, "exact total price in US cents from `closeout get` (default: fetched automatically)")
	f.StringVar(&in.PayWith, "pay-with", "", "payment method: usdc or card (default: account credit)")
	f.StringVar(&in.USDCCheckoutID, "usdc-checkout-id", "", "usdc checkoutId from an earlier PAYMENT_REQUIRED response")
	f.StringVar(&in.CardPaymentID, "card-payment-id", "", "cardPaymentId from an earlier PAYMENT_REQUIRED response")
	f.BoolVar(&in.DryRun, "dry-run", false, "validate and price without charging or claiming")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
