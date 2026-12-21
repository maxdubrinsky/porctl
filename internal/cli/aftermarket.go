package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newAftermarketCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "aftermarket",
		Short: "Search aftermarket domain listings",
	}
	cmd.AddCommand(a.newAftermarketSearchCmd())
	return cmd
}

func (a *App) newAftermarketSearchCmd() *cobra.Command {
	var opts porkbun.AftermarketSearchOptions
	c := &cobra.Command{
		Use:   "search <query>",
		Short: "Search aftermarket domain listings",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl aftermarket search coffee\n" +
			"  porctl aftermarket search coffee.com --sale-type buy_now --price-max 500000\n" +
			"  porctl aftermarket search coffee -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			switch opts.SaleType {
			case "", "buy_now", "make_offer", "auction":
			default:
				return fmt.Errorf("invalid sale type %q: want buy_now, make_offer, or auction", opts.SaleType)
			}
			if opts.Limit < 0 || opts.Limit > 200 {
				return fmt.Errorf("invalid limit %d: want 1-200", opts.Limit)
			}
			if opts.PriceMin < 0 || opts.PriceMax < 0 {
				return fmt.Errorf("price filters must be non-negative cents")
			}
			opts.Query = args[0]
			res, err := a.client().Aftermarket.Search(cmd.Context(), opts)
			if err != nil {
				return err
			}
			return a.emit(cmd, res, aftermarketListingsTable(res), "No aftermarket listings found.")
		},
	}
	f := c.Flags()
	f.StringVar(&opts.TLD, "tld", "", "only listings on this TLD")
	f.StringVar(&opts.SaleType, "sale-type", "", "only this kind of listing: buy_now|make_offer|auction")
	f.IntVar(&opts.PriceMin, "price-min", 0, "minimum price in US cents")
	f.IntVar(&opts.PriceMax, "price-max", 0, "maximum price in US cents")
	f.IntVar(&opts.Limit, "limit", 0, "number of listings to return (1-200, default 50)")
	return c
}

func aftermarketListingsTable(res *porkbun.AftermarketSearchResult) *Table {
	t := &Table{Columns: []string{"DOMAIN", "SALE", "PRICE", "SOURCE", "FAST-TRANSFER", "BUY-URL"}}
	add := func(l porkbun.AftermarketListing) {
		price := l.PriceDisplay
		if price == "" && l.Price.Int() > 0 {
			price = porkbunDollars(l.Price.Int())
		}
		t.AddRow(l.Domain, l.SaleType, price, l.Source, boolStr(l.FastTransfer.Bool()), l.BuyURL)
	}
	if res.ExactMatch != nil {
		add(*res.ExactMatch)
	}
	for _, l := range res.Listings {
		if res.ExactMatch != nil && l == *res.ExactMatch {
			continue
		}
		add(l)
	}
	return t
}
