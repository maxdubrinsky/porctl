package cli

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newEmailCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "email",
		Short: "Manage email mailboxes and forwards",
	}
	cmd.AddCommand(
		a.newEmailForwardsCmd(),
		a.newEmailAddForwardCmd(),
		a.newEmailDeleteForwardCmd(),
		a.newEmailMailboxesCmd(),
		a.newEmailSetupMailboxCmd(),
		a.newEmailCreateMailboxCmd(),
		a.newEmailRenewMailboxCmd(),
	)
	return cmd
}

func emailForwardsTable(forwards []porkbun.EmailForward) *Table {
	t := &Table{Columns: []string{"ADDRESS", "FORWARD-TO", "CREATED"}}
	for _, f := range forwards {
		created := f.Created
		if created == "" {
			created = "-"
		}
		t.AddRow(f.Address, f.ForwardTo, created)
	}
	return t
}

func emailMailboxesTable(mailboxes []porkbun.EmailMailbox) *Table {
	t := &Table{Columns: []string{"ID", "ADDRESS", "STATUS", "TRIAL", "EXPIRES", "QUOTA", "AUTO-RENEW", "RENEWAL"}}
	for _, m := range mailboxes {
		address := "-"
		if m.Address != nil && *m.Address != "" {
			address = *m.Address
		}
		expires := dateOnly(m.Expires)
		if expires == "" {
			expires = "-"
		}
		quota := m.Quota
		if quota == "" {
			quota = "-"
		}
		renewal := "-"
		if m.RenewalPrice > 0 {
			renewal = porkbunDollars(m.RenewalPrice)
		}
		t.AddRow(strconv.Itoa(m.ID), address, m.Status, boolStr(m.Trial), expires, quota, boolStr(m.AutoRenews), renewal)
	}
	return t
}

func emailMailboxAddress(m *porkbun.EmailMailbox, fallback string) string {
	if m != nil && m.Address != nil && *m.Address != "" {
		return *m.Address
	}
	return fallback
}

func (a *App) newEmailForwardsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "forwards <domain>",
		Aliases: []string{"list"},
		Short:   "List email forwards for a domain",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl email forwards example.com\n  porctl email forwards example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Email.GetForwards(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, res, emailForwardsTable(res.Forwards), "No email forwards found.")
		},
	}
}

func (a *App) newEmailAddForwardCmd() *cobra.Command {
	registerMutating("email add-forward")
	var (
		address           string
		forwardTo         string
		confirmDNSChanges bool
		dryRun            bool
	)
	c := &cobra.Command{
		Use:   "add-forward <domain>",
		Short: "Add an email forward",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl email add-forward example.com --address info --to me@example.net\n" +
			"  porctl email add-forward example.com --address info --to me@example.net --confirm-dns-changes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Email.AddForward(cmd.Context(), args[0], porkbun.EmailForwardInput{
				Address:           address,
				ForwardTo:         forwardTo,
				ConfirmDNSChanges: confirmDNSChanges,
				DryRun:            dryRun,
			})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := fmt.Sprintf("Forwarding %s to %s", res.Address, res.ForwardTo)
			if dryRun {
				human = fmt.Sprintf("Dry run: would forward %s to %s", res.Address, res.ForwardTo)
			}
			payload := map[string]any{
				"status":    "success",
				"domain":    args[0],
				"address":   res.Address,
				"forwardTo": res.ForwardTo,
				"limits":    res.Limits,
			}
			if res.DNSChanges != nil {
				payload["dnsChanges"] = res.DNSChanges
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVarP(&address, "address", "a", "", "address at the domain to forward, e.g. info (required)")
	f.StringVar(&forwardTo, "to", "", "destination mailbox (required)")
	f.BoolVar(&confirmDNSChanges, "confirm-dns-changes", false, "agree to the apex DNS changes needed for forwarding")
	f.BoolVar(&dryRun, "dry-run", false, "preview the change without applying it")
	_ = c.MarkFlagRequired("address")
	_ = c.MarkFlagRequired("to")
	return c
}

func (a *App) newEmailDeleteForwardCmd() *cobra.Command {
	registerMutating("email delete-forward")
	var yes bool
	c := &cobra.Command{
		Use:     "delete-forward <domain> <address> <forward-to>",
		Aliases: []string{"rm-forward"},
		Short:   "Delete an email forward",
		Args:    cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, address, forwardTo := args[0], args[1], args[2]
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to delete without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Delete forward %s -> %s on %s?", address, forwardTo, domain))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().Email.DeleteForward(cmd.Context(), domain, address, forwardTo)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			return a.success(cmd,
				fmt.Sprintf("Deleted forward %s -> %s", res.Address, res.ForwardTo),
				map[string]any{
					"status":            "success",
					"domain":            domain,
					"address":           res.Address,
					"forwardTo":         res.ForwardTo,
					"dnsRecordsRemoved": res.DNSRecordsRemoved,
				})
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newEmailMailboxesCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "mailboxes <domain>",
		Aliases: []string{"list-mailboxes"},
		Short:   "List email hosting mailboxes for a domain",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl email mailboxes example.com\n  porctl email mailboxes example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Email.GetMailboxes(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, res, emailMailboxesTable(res.Mailboxes), "No mailboxes found.")
		},
	}
}

func (a *App) newEmailSetupMailboxCmd() *cobra.Command {
	registerMutating("email setup-mailbox")
	var (
		address           string
		password          string
		mailboxID         int
		confirmDNSChanges bool
		dryRun            bool
	)
	c := &cobra.Command{
		Use:   "setup-mailbox <domain>",
		Short: "Set up a waiting mailbox",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl email setup-mailbox example.com --address me\n" +
			"  porctl email setup-mailbox example.com --address me --mailbox-id 8095474 --confirm-dns-changes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Email.SetupMailbox(cmd.Context(), args[0], porkbun.EmailSetupMailboxInput{
				Address:           address,
				Password:          password,
				ConfirmDNSChanges: confirmDNSChanges,
				DryRun:            dryRun,
				MailboxID:         mailboxID,
			})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			addr := emailMailboxAddress(res.Mailbox, address)
			human := fmt.Sprintf("Set up mailbox %s", addr)
			if dryRun {
				human = fmt.Sprintf("Dry run: would set up mailbox %s", addr)
			}
			if res.PasswordGenerated && res.Password != "" {
				human += fmt.Sprintf(" (generated password: %s)", res.Password)
			}
			payload := map[string]any{
				"status":            "success",
				"domain":            args[0],
				"mailbox":           res.Mailbox,
				"passwordGenerated": res.PasswordGenerated,
			}
			if res.Password != "" {
				payload["password"] = res.Password
			}
			if res.DNSChanges != nil {
				payload["dnsChanges"] = res.DNSChanges
			}
			if len(res.ClientSettings) > 0 {
				payload["clientSettings"] = res.ClientSettings
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVarP(&address, "address", "a", "", "mailbox address, or the part before the @ (required)")
	f.StringVar(&password, "password", "", "mailbox password (omit to have one generated and returned once)")
	f.IntVar(&mailboxID, "mailbox-id", 0, "id of the waiting mailbox to set up (default: the first one)")
	f.BoolVar(&confirmDNSChanges, "confirm-dns-changes", false, "agree to the apex DNS changes needed for mail hosting")
	f.BoolVar(&dryRun, "dry-run", false, "preview the change without applying it")
	_ = c.MarkFlagRequired("address")
	return c
}

func (a *App) newEmailCreateMailboxCmd() *cobra.Command {
	registerMutating("email create-mailbox")
	var (
		address           string
		password          string
		cost              int
		confirmDNSChanges bool
		dryRun            bool
		payWith           string
		cardPaymentID     string
		usdcCheckoutID    string
		yes               bool
	)
	c := &cobra.Command{
		Use:   "create-mailbox <domain>",
		Short: "Buy and set up an email hosting mailbox",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl email create-mailbox example.com --address me --cost 3600 --yes\n" +
			"  porctl email create-mailbox example.com --address me --cost 0 --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !dryRun && !yes {
				if !isInteractive() {
					return errors.New("refusing to buy a mailbox without --yes (non-interactive session)")
				}
				price := "the current price"
				if cost > 0 {
					price = porkbunDollars(cost)
				}
				ok, err := confirm(cmd, fmt.Sprintf("Buy mailbox %s@%s for %s?", address, args[0], price))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().Email.CreateMailbox(cmd.Context(), args[0], porkbun.EmailCreateMailboxInput{
				Address:           address,
				Password:          password,
				ConfirmDNSChanges: confirmDNSChanges,
				DryRun:            dryRun,
				Cost:              cost,
				AgreeToTerms:      true,
				PayWith:           payWith,
				CardPaymentID:     cardPaymentID,
				USDCCheckoutID:    usdcCheckoutID,
			})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			addr := emailMailboxAddress(res.Mailbox, address)
			human := fmt.Sprintf("Created mailbox %s", addr)
			if dryRun {
				human = fmt.Sprintf("Dry run: would create mailbox %s", addr)
			} else if res.Charged > 0 {
				human += fmt.Sprintf(" (charged %s)", porkbunDollars(res.Charged))
			}
			if res.PasswordGenerated && res.Password != "" {
				human += fmt.Sprintf(" (generated password: %s)", res.Password)
			}
			payload := map[string]any{
				"status":            "success",
				"domain":            args[0],
				"mailbox":           res.Mailbox,
				"passwordGenerated": res.PasswordGenerated,
				"orderId":           res.OrderID,
				"charged":           res.Charged,
			}
			if res.Password != "" {
				payload["password"] = res.Password
			}
			if res.DNSChanges != nil {
				payload["dnsChanges"] = res.DNSChanges
			}
			if len(res.ClientSettings) > 0 {
				payload["clientSettings"] = res.ClientSettings
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVarP(&address, "address", "a", "", "mailbox address, or the part before the @ (required)")
	f.StringVar(&password, "password", "", "mailbox password (omit to have one generated and returned once)")
	f.IntVar(&cost, "cost", 0, "price in cents matching /email/getMailboxes (0 with --dry-run quotes it)")
	f.BoolVar(&confirmDNSChanges, "confirm-dns-changes", false, "agree to the apex DNS changes needed for mail hosting")
	f.BoolVar(&dryRun, "dry-run", false, "preview the charge and DNS changes without buying")
	f.StringVar(&payWith, "pay-with", "", "pay directly instead of from account credit: card|usdc")
	f.StringVar(&cardPaymentID, "card-payment-id", "", "card payment id (with --pay-with card)")
	f.StringVar(&usdcCheckoutID, "usdc-checkout-id", "", "USDC checkout id (with --pay-with usdc)")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	_ = c.MarkFlagRequired("address")
	return c
}

func (a *App) newEmailRenewMailboxCmd() *cobra.Command {
	registerMutating("email renew-mailbox")
	var (
		mailboxID      int
		address        string
		cost           int
		payWith        string
		cardPaymentID  string
		usdcCheckoutID string
		dryRun         bool
		yes            bool
	)
	c := &cobra.Command{
		Use:   "renew-mailbox <domain>",
		Short: "Renew a mailbox for a year",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl email renew-mailbox example.com --mailbox-id 8095474 --cost 3600 --yes\n" +
			"  porctl email renew-mailbox example.com --address me --cost 0 --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if mailboxID == 0 && address == "" {
				return errors.New("specify --mailbox-id or --address")
			}
			if !dryRun && !yes {
				if !isInteractive() {
					return errors.New("refusing to renew a mailbox without --yes (non-interactive session)")
				}
				price := "the current price"
				if cost > 0 {
					price = porkbunDollars(cost)
				}
				ok, err := confirm(cmd, fmt.Sprintf("Renew mailbox on %s for %s?", args[0], price))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().Email.RenewMailbox(cmd.Context(), args[0], porkbun.EmailRenewMailboxInput{
				MailboxID:      mailboxID,
				Address:        address,
				Cost:           cost,
				AgreeToTerms:   true,
				PayWith:        payWith,
				CardPaymentID:  cardPaymentID,
				USDCCheckoutID: usdcCheckoutID,
				DryRun:         dryRun,
			})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := fmt.Sprintf("Renewed mailbox on %s", args[0])
			if dryRun {
				human = fmt.Sprintf("Dry run: would renew mailbox on %s", args[0])
				if res.ExpiresAfter != "" {
					human += fmt.Sprintf(" (expires after %s)", res.ExpiresAfter)
				}
			} else if res.Charged > 0 {
				human += fmt.Sprintf(" (charged %s)", porkbunDollars(res.Charged))
			}
			payload := map[string]any{
				"status":  "success",
				"domain":  args[0],
				"mailbox": res.Mailbox,
				"orderId": res.OrderID,
				"charged": res.Charged,
			}
			if res.ExpiresAfter != "" {
				payload["expiresAfter"] = res.ExpiresAfter
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.IntVar(&mailboxID, "mailbox-id", 0, "mailbox id to renew")
	f.StringVarP(&address, "address", "a", "", "mailbox address, or the part before the @")
	f.IntVar(&cost, "cost", 0, "renewal price in cents matching /email/getMailboxes (0 with --dry-run quotes it)")
	f.StringVar(&payWith, "pay-with", "", "pay directly instead of from account credit: card|usdc")
	f.StringVar(&cardPaymentID, "card-payment-id", "", "card payment id (with --pay-with card)")
	f.StringVar(&usdcCheckoutID, "usdc-checkout-id", "", "USDC checkout id (with --pay-with usdc)")
	f.BoolVar(&dryRun, "dry-run", false, "preview the charge and expiry without renewing")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
