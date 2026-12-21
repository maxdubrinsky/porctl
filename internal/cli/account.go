package cli

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newAccountCmd() *cobra.Command {
	cmd := &cobra.Command{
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
	cmd.AddCommand(
		a.newAccountAutoTopupCmd(),
		a.newAccountAutoTopupSetCmd(),
		a.newAccountInvoicesCmd(),
		a.newAccountInvoiceCmd(),
		a.newAccountInvoicePDFCmd(),
		a.newAccountTopupCmd(),
		a.newAccountTopupCryptoCmd(),
		a.newAccountTopupCryptoStatusCmd(),
		a.newAccountTopupMppCmd(),
		a.newAccountVerifyEmailSendCmd(),
		a.newAccountVerifyEmailConfirmCmd(),
		a.newAccountVerifyPhoneSendCmd(),
		a.newAccountVerifyPhoneConfirmCmd(),
	)
	return cmd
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

func requireActionConfirm(cmd *cobra.Command, yes bool, prompt string) (bool, error) {
	if yes {
		return true, nil
	}
	if !isInteractive() {
		return false, errors.New("refusing to continue without --yes (non-interactive session)")
	}
	ok, err := confirm(cmd, prompt)
	if err != nil {
		return false, err
	}
	if !ok {
		fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
	}
	return ok, nil
}

func (a *App) newAccountAutoTopupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "auto-topup",
		Short: "Show auto top-up settings",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			cfg, err := a.client().AutoTopup(cmd.Context())
			if err != nil {
				return err
			}
			warnWarnings(cmd, cfg.Warnings)
			tbl := &Table{Columns: []string{"FIELD", "VALUE"}}
			tbl.AddRow("enabled", boolStr(cfg.Enabled))
			tbl.AddRow("threshold", dollarsOrText(cfg.Threshold, "off"))
			tbl.AddRow("amount", dollarsOrText(cfg.Amount, "not set"))
			tbl.AddRow("effective amount", porkbunDollars(cfg.EffectiveAmount))
			tbl.AddRow("default amount", porkbunDollars(cfg.DefaultAmount))
			tbl.AddRow("balance", porkbunDollars(cfg.Balance))
			tbl.AddRow("payment method on file", boolStr(cfg.PaymentMethodOnFile))
			tbl.AddRow("charges today", fmt.Sprintf("%d/%d", cfg.ChargesToday, cfg.MaxChargesPerDay))
			tbl.AddRow("charges this month", fmt.Sprintf("%d/%d", cfg.ChargesThisMonth, cfg.MaxChargesPerMonth))
			for _, card := range cfg.Cards {
				desc := strings.TrimSpace(card.Brand + " " + card.Last4)
				tbl.AddRow("card ("+card.Role+")", fmt.Sprintf("%s [%s]", desc, card.Status))
			}
			return a.emit(cmd, cfg, tbl, "")
		},
	}
}

func (a *App) newAccountAutoTopupSetCmd() *cobra.Command {
	registerMutating("account auto-topup-set")
	var (
		enabled, dryRun   bool
		threshold, amount int
		yes               bool
	)
	c := &cobra.Command{
		Use:   "auto-topup-set",
		Short: "Configure auto top-up",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			f := cmd.Flags()
			req := porkbun.AutoTopupRequest{DryRun: dryRun}
			if f.Changed("enabled") {
				v := enabled
				req.Enabled = &v
			}
			if f.Changed("threshold") {
				v := threshold
				req.Threshold = &v
			}
			if f.Changed("amount") {
				v := amount
				req.Amount = &v
			}
			if req.Enabled == nil && req.Threshold == nil && req.Amount == nil && !dryRun {
				return errors.New("specify at least one of --enabled, --threshold, or --amount")
			}
			if req.Enabled != nil && *req.Enabled && !dryRun {
				ok, err := requireActionConfirm(cmd, yes, "Enable auto top-up? This lets the account charge your saved payment method automatically.")
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			cfg, err := a.client().SetAutoTopup(cmd.Context(), req)
			if err != nil {
				return err
			}
			warnWarnings(cmd, cfg.Warnings)
			return a.success(cmd,
				fmt.Sprintf("Auto top-up updated: enabled=%s threshold=%s amount=%s",
					boolStr(cfg.Enabled), dollarsOrText(cfg.Threshold, "off"), dollarsOrText(cfg.Amount, "not set")),
				cfg)
		},
	}
	f := c.Flags()
	f.BoolVar(&enabled, "enabled", false, "turn auto top-up on or off")
	f.IntVar(&threshold, "threshold", 0, "balance in cents below which a top-up fires")
	f.IntVar(&amount, "amount", 0, "top-up amount in cents")
	f.BoolVar(&dryRun, "dry-run", false, "validate only; change nothing")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newAccountInvoicesCmd() *cobra.Command {
	var year, start, limit int
	c := &cobra.Command{
		Use:   "invoices",
		Short: "List account invoices",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Invoices(cmd.Context(), &porkbun.InvoiceListOptions{Year: year, Start: start, Limit: limit})
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"ID", "DATE", "STATE", "TOTAL", "ITEMS", "DOMAINS"}}
			for _, inv := range res.Invoices {
				tbl.AddRow(strconv.Itoa(inv.ID), inv.Date, inv.State, inv.Total, strconv.Itoa(inv.ItemCount), strings.Join(inv.Domains, ", "))
			}
			return a.emit(cmd, res, tbl, "No invoices found.")
		},
	}
	f := c.Flags()
	f.IntVar(&year, "year", 0, "filter by year")
	f.IntVar(&start, "start", 0, "pagination offset")
	f.IntVar(&limit, "limit", 0, "maximum invoices (1-100)")
	return c
}

func (a *App) newAccountInvoiceCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "invoice <orderId>",
		Short: "Show one invoice",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid order ID %q: %w", args[0], err)
			}
			inv, err := a.client().Invoice(cmd.Context(), id)
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"FIELD", "VALUE"}}
			tbl.AddRow("id", strconv.Itoa(inv.ID))
			tbl.AddRow("date", inv.Date)
			tbl.AddRow("state", inv.State)
			tbl.AddRow("total", inv.Total)
			tbl.AddRow("gross", porkbunDollars(inv.GrossCents))
			tbl.AddRow("refunded", porkbunDollars(inv.RefundedCents))
			tbl.AddRow("currency", inv.Currency)
			if inv.BillTo.Name != "" {
				tbl.AddRow("bill to", inv.BillTo.Name)
			}
			tbl.AddRow("payment methods", strings.Join(inv.PaymentMethods, ", "))
			for _, it := range inv.Items {
				tbl.AddRow("item", fmt.Sprintf("%s %s %s", it.Domain, it.Product, porkbunDollars(it.PriceCents)))
			}
			if inv.URL != "" {
				tbl.AddRow("url", inv.URL)
			}
			if inv.DownloadURL != "" {
				tbl.AddRow("download", inv.DownloadURL)
			}
			return a.emit(cmd, inv, tbl, "")
		},
	}
}

func (a *App) newAccountInvoicePDFCmd() *cobra.Command {
	var out string
	c := &cobra.Command{
		Use:   "invoice-pdf <orderId>",
		Short: "Download an invoice PDF",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid order ID %q: %w", args[0], err)
			}
			pdf, err := a.client().InvoicePDF(cmd.Context(), id)
			if err != nil {
				return err
			}
			data, err := base64.StdEncoding.DecodeString(pdf.ContentBase64)
			if err != nil {
				return fmt.Errorf("decode invoice PDF: %w", err)
			}
			if out != "" {
				if err := os.WriteFile(out, data, 0o644); err != nil {
					return err
				}
				return a.success(cmd,
					fmt.Sprintf("Wrote %s (%d bytes)", out, len(data)),
					map[string]any{"status": "success", "path": out, "sizeBytes": len(data)})
			}
			format, err := parseFormat(a.output)
			if err != nil {
				return err
			}
			if format == formatJSON {
				return renderJSON(cmd.OutOrStdout(), pdf)
			}
			_, err = cmd.OutOrStdout().Write(data)
			return err
		},
	}
	c.Flags().StringVar(&out, "out", "", "file to write the PDF to")
	return c
}

func (a *App) newAccountTopupCmd() *cobra.Command {
	registerMutating("account topup")
	var (
		amount      int
		dryRun, yes bool
	)
	c := &cobra.Command{
		Use:   "topup",
		Short: "Top up account credit now",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			opts := porkbun.TopupOptions{DryRun: dryRun}
			if cmd.Flags().Changed("amount") {
				if amount <= 0 {
					return errors.New("--amount must be a positive number of cents")
				}
				v := amount
				opts.Amount = &v
			}
			if !dryRun {
				ok, err := requireActionConfirm(cmd, yes, "Charge the saved payment method and top up account credit now?")
				if err != nil || !ok {
					return err
				}
			}
			res, err := a.client().Topup(cmd.Context(), opts)
			if err != nil {
				return err
			}
			msg := fmt.Sprintf("Charged %s; balance %s", porkbunDollars(res.Charged), porkbunDollars(res.Balance))
			if res.Simulated {
				msg = fmt.Sprintf("Simulated top-up of %s; balance %s", porkbunDollars(res.Charged), porkbunDollars(res.Balance))
			}
			if dryRun {
				msg = fmt.Sprintf("Dry run: would charge %s", porkbunDollars(res.Charged))
			}
			return a.success(cmd, msg, res)
		},
	}
	f := c.Flags()
	f.IntVar(&amount, "amount", 0, "one-off amount in cents (500-50000)")
	f.BoolVar(&dryRun, "dry-run", false, "preview the charge without making it")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newAccountTopupCryptoCmd() *cobra.Command {
	registerMutating("account topup-crypto")
	var (
		amount      int
		dryRun, yes bool
	)
	c := &cobra.Command{
		Use:   "topup-crypto",
		Short: "Open a USDC (x402) top-up checkout",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if amount <= 0 {
				return errors.New("--amount must be a positive number of cents")
			}
			if !dryRun {
				ok, err := requireActionConfirm(cmd, yes, fmt.Sprintf("Open a USDC top-up checkout for %s?", porkbunDollars(amount)))
				if err != nil || !ok {
					return err
				}
			}
			res, err := a.client().TopupCrypto(cmd.Context(), amount, dryRun)
			if err != nil {
				return err
			}
			msg := fmt.Sprintf("Opened USDC checkout %s for %s; pay at %s", res.CheckoutID, porkbunDollars(res.AmountCents), res.PayURL)
			if res.X402URL != "" {
				msg += " (x402: " + res.X402URL + ")"
			}
			if dryRun {
				msg = fmt.Sprintf("Dry run: eligible for a USDC checkout of %s", porkbunDollars(amount))
			}
			return a.success(cmd, msg, res)
		},
	}
	f := c.Flags()
	f.IntVar(&amount, "amount", 0, "checkout amount in cents (100-50000)")
	_ = c.MarkFlagRequired("amount")
	f.BoolVar(&dryRun, "dry-run", false, "check eligibility only; creates no checkout")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newAccountTopupCryptoStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "topup-crypto-status <checkoutId>",
		Short: "Show the status of a USDC top-up",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			st, err := a.client().TopupCryptoStatus(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"FIELD", "VALUE"}}
			tbl.AddRow("checkout", st.CheckoutID)
			tbl.AddRow("state", st.State)
			tbl.AddRow("credited", boolStr(st.Credited))
			tbl.AddRow("balance", porkbunDollars(st.BalanceCents))
			return a.emit(cmd, st, tbl, "")
		},
	}
}

func (a *App) newAccountTopupMppCmd() *cobra.Command {
	registerMutating("account topup-mpp")
	var (
		amount      int
		dryRun, yes bool
	)
	c := &cobra.Command{
		Use:   "topup-mpp",
		Short: "Create an MPP card top-up payment link",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if amount <= 0 {
				return errors.New("--amount must be a positive number of cents")
			}
			if !dryRun {
				ok, err := requireActionConfirm(cmd, yes, fmt.Sprintf("Create an MPP card top-up payment link for %s?", porkbunDollars(amount)))
				if err != nil || !ok {
					return err
				}
			}
			res, err := a.client().TopupMpp(cmd.Context(), amount, dryRun)
			if err != nil {
				return err
			}
			msg := fmt.Sprintf("Created MPP payment link for %s: %s", porkbunDollars(res.AmountCents), res.PayURL)
			if dryRun {
				msg = fmt.Sprintf("Dry run: eligible for an MPP top-up of %s", porkbunDollars(amount))
			}
			return a.success(cmd, msg, res)
		},
	}
	f := c.Flags()
	f.IntVar(&amount, "amount", 0, "credit to add in cents (500-50000)")
	_ = c.MarkFlagRequired("amount")
	f.BoolVar(&dryRun, "dry-run", false, "check eligibility and limits only")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newAccountVerifyEmailSendCmd() *cobra.Command {
	registerMutating("account verify-email-send")
	return &cobra.Command{
		Use:   "verify-email-send",
		Short: "Email a verification code to the account's address",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().VerifyEmailSend(cmd.Context())
			if err != nil {
				return err
			}
			msg := "Verification email sent"
			if res.AlreadyVerified {
				msg = "Email already verified"
			} else if res.CodeAlreadySent {
				msg = "Verification code already sent"
			} else if res.SentTo != "" {
				msg = "Verification email sent to " + res.SentTo
			}
			return a.success(cmd, msg, res)
		},
	}
}

func (a *App) newAccountVerifyEmailConfirmCmd() *cobra.Command {
	registerMutating("account verify-email-confirm")
	return &cobra.Command{
		Use:   "verify-email-confirm <code>",
		Short: "Confirm the email verification code",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().VerifyEmailConfirm(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			msg := "Email verified"
			if res.AlreadyVerified {
				msg = "Email already verified"
			}
			return a.success(cmd, msg, res)
		},
	}
}

func (a *App) newAccountVerifyPhoneSendCmd() *cobra.Command {
	registerMutating("account verify-phone-send")
	var (
		channel string
		dryRun  bool
	)
	c := &cobra.Command{
		Use:   "verify-phone-send",
		Short: "Text or call a verification code to the account's phone",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if channel != "sms" && channel != "call" {
				return errors.New("--channel must be sms or call")
			}
			res, err := a.client().VerifyPhoneSend(cmd.Context(), channel, dryRun)
			if err != nil {
				return err
			}
			msg := "Verification code sent"
			if res.AlreadyVerified {
				msg = "Phone already verified"
			} else if res.CodeAlreadySent {
				msg = "Verification code already sent"
			} else if res.SentTo != "" {
				msg = "Verification code sent to " + res.SentTo
			}
			return a.success(cmd, msg, res)
		},
	}
	c.Flags().StringVar(&channel, "channel", "sms", "delivery channel: sms or call")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate only")
	return c
}

func (a *App) newAccountVerifyPhoneConfirmCmd() *cobra.Command {
	registerMutating("account verify-phone-confirm")
	return &cobra.Command{
		Use:   "verify-phone-confirm <code>",
		Short: "Confirm the phone verification code",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().VerifyPhoneConfirm(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			msg := "Phone verified"
			if res.AlreadyVerified {
				msg = "Phone already verified"
			}
			return a.success(cmd, msg, res)
		},
	}
}
