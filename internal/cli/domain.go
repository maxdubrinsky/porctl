package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newDomainCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "domain",
		Aliases: []string{"domains"},
		Short:   "List and inspect domains",
	}
	cmd.AddCommand(
		a.newDomainListCmd(),
		a.newDomainCheckCmd(),
		a.newDomainCheckBulkCmd(),
		a.newDomainGetCmd(),
		a.newDomainAutoRenewCmd(),
		a.newDomainContactsCmd(),
		a.newDomainUpdateContactsCmd(),
		a.newDomainRequirementsCmd(),
		a.newDomainTransferSetupCmd(),
		a.newDomainPrepareTransferCmd(),
		a.newDomainStartTransferCmd(),
		a.newDomainCancelTransferCmd(),
		a.newDomainUpdateTransferAuthCodeCmd(),
	)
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

func (a *App) newDomainCheckBulkCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check-bulk <domain>...",
		Short: "Check availability and pricing for up to 25 domains",
		Args:  cobra.MinimumNArgs(1),
		Example: "  porctl domain check-bulk example.com example.net\n" +
			"  porctl domain check-bulk example.com example.net -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Domains.CheckBulk(cmd.Context(), args)
			if err != nil {
				return err
			}
			return a.emit(cmd, res, domainCheckBulkTable(res), "No domains checked.")
		},
	}
}

func (a *App) newDomainContactsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "contacts <domain>",
		Short: "Show a domain's contacts",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain contacts example.com\n" +
			"  porctl domain contacts example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			contacts, err := a.client().Domains.GetContacts(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, map[string]any{"contacts": contacts}, domainContactsTable(contacts), "No contacts found.")
		},
	}
}

func (a *App) newDomainUpdateContactsCmd() *cobra.Command {
	registerMutating("domain update-contacts")
	var (
		role                    string
		contact                 porkbun.DomainContact
		dryRun                  bool
		addressValidationChoice string
	)
	c := &cobra.Command{
		Use:   "update-contacts <domain>",
		Short: "Update one or all domain contacts",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain update-contacts example.com --role registrant \\\n" +
			"    --first-name Ada --last-name Lovelace --organization \"Analytical Engines\" \\\n" +
			"    --address1 \"1 Countess Rd\" --city London --postal-code \"NW5 1AA\" --country GB \\\n" +
			"    --phone 2071234567 --phone-country-code 44 --email ada@example.com",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			switch addressValidationChoice {
			case "", "accept_suggestion", "use_as_entered":
			default:
				return fmt.Errorf("invalid address validation choice %q: want accept_suggestion or use_as_entered", addressValidationChoice)
			}
			in := porkbun.UpdateContactsInput{
				DryRun:                  dryRun,
				AddressValidationChoice: addressValidationChoice,
			}
			ct := contact
			switch strings.ToLower(role) {
			case "all":
				in.Contact = &ct
			case "registrant":
				in.Contacts = &porkbun.DomainContacts{Registrant: &ct}
			case "admin":
				in.Contacts = &porkbun.DomainContacts{Admin: &ct}
			case "tech":
				in.Contacts = &porkbun.DomainContacts{Tech: &ct}
			case "billing":
				in.Contacts = &porkbun.DomainContacts{Billing: &ct}
			default:
				return fmt.Errorf("invalid role %q: want registrant, admin, tech, billing, or all", role)
			}
			res, err := a.client().Domains.UpdateContacts(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := res.Message
			if human == "" {
				if dryRun {
					human = fmt.Sprintf("Dry run: contact update for %s validated", args[0])
				} else {
					human = fmt.Sprintf("Updated contacts for %s", args[0])
				}
			}
			return a.success(cmd, human, res)
		},
	}
	f := c.Flags()
	f.StringVar(&role, "role", "", "role to update: registrant, admin, tech, billing, or all (required)")
	f.StringVar(&contact.FirstName, "first-name", "", "first name (required)")
	f.StringVar(&contact.LastName, "last-name", "", "last name")
	f.StringVar(&contact.Organization, "organization", "", "organization")
	f.StringVar(&contact.Address1, "address1", "", "street address (required)")
	f.StringVar(&contact.Address2, "address2", "", "street address line 2")
	f.StringVar(&contact.Address3, "address3", "", "street address line 3")
	f.StringVar(&contact.City, "city", "", "city (required)")
	f.StringVar(&contact.State, "state", "", "state or province")
	f.StringVar(&contact.PostalCode, "postal-code", "", "postal code (required)")
	f.StringVar(&contact.Country, "country", "", "ISO 3166-1 alpha-2 country code (required)")
	f.StringVar(&contact.Phone, "phone", "", "national phone number, digits only (required)")
	f.StringVar(&contact.PhoneCountryCode, "phone-country-code", "", "numeric international calling code (required)")
	f.StringVar(&contact.Fax, "fax", "", "fax number")
	f.StringVar(&contact.Email, "email", "", "email address (required)")
	f.BoolVar(&dryRun, "dry-run", false, "validate and report without applying the change")
	f.StringVar(&addressValidationChoice, "address-validation-choice", "", "after ADDRESS_VALIDATION_REQUIRED: accept_suggestion or use_as_entered")
	_ = c.MarkFlagRequired("role")
	_ = c.MarkFlagRequired("first-name")
	_ = c.MarkFlagRequired("address1")
	_ = c.MarkFlagRequired("city")
	_ = c.MarkFlagRequired("postal-code")
	_ = c.MarkFlagRequired("country")
	_ = c.MarkFlagRequired("phone")
	_ = c.MarkFlagRequired("phone-country-code")
	_ = c.MarkFlagRequired("email")
	return c
}

func (a *App) newDomainRequirementsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "requirements <tld>",
		Short: "Show registration requirements for a TLD",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain requirements com\n" +
			"  porctl domain requirements us -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			tld := strings.TrimPrefix(args[0], ".")
			req, err := a.client().Domains.GetRegistrationRequirements(cmd.Context(), tld)
			if err != nil {
				return err
			}
			return a.emit(cmd, req, domainRequirementsTable(req), "")
		},
	}
}

func (a *App) newDomainTransferSetupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "transfer-setup <domain>",
		Short: "Show the DNS setup state of an in-flight inbound transfer",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain transfer-setup example.com\n" +
			"  porctl domain transfer-setup example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			setup, err := a.client().Domains.GetTransferSetup(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, setup, domainTransferSetupTable(setup), "")
		},
	}
}

func (a *App) newDomainPrepareTransferCmd() *cobra.Command {
	registerMutating("domain prepare-transfer")
	var dryRun bool
	c := &cobra.Command{
		Use:   "prepare-transfer <domain>",
		Short: "Create the Porkbun DNS zone for a held inbound transfer",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain prepare-transfer example.com\n" +
			"  porctl domain prepare-transfer example.com --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Domains.PrepareTransfer(cmd.Context(), args[0], porkbun.TransferPrepareOptions{DryRun: dryRun})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := res.Message
			if human == "" {
				if dryRun {
					human = fmt.Sprintf("Dry run: transfer zone for %s ready", args[0])
				} else {
					human = fmt.Sprintf("Prepared transfer zone for %s", args[0])
				}
			}
			return a.success(cmd, human, res)
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate without creating the zone")
	return c
}

func (a *App) newDomainStartTransferCmd() *cobra.Command {
	registerMutating("domain start-transfer")
	var (
		yes    bool
		force  bool
		dryRun bool
	)
	c := &cobra.Command{
		Use:   "start-transfer <domain>",
		Short: "Release a held inbound transfer to the registry",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain start-transfer example.com\n" +
			"  porctl domain start-transfer example.com --force --yes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			ok, err := domainConfirmIrreversible(cmd, yes, dryRun, fmt.Sprintf("Release the held transfer for %s to the registry?", args[0]))
			if err != nil || !ok {
				return err
			}
			res, err := a.client().Domains.StartTransfer(cmd.Context(), args[0], porkbun.TransferStartOptions{Force: force, DryRun: dryRun})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := res.Message
			if human == "" {
				if dryRun {
					human = fmt.Sprintf("Dry run: release of %s would succeed", args[0])
				} else {
					human = fmt.Sprintf("Released transfer for %s", args[0])
				}
			}
			return a.success(cmd, human, res)
		},
	}
	f := c.Flags()
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	f.BoolVar(&force, "force", false, "release even though the DNS zone is empty")
	f.BoolVar(&dryRun, "dry-run", false, "validate without releasing the transfer")
	return c
}

func (a *App) newDomainCancelTransferCmd() *cobra.Command {
	registerMutating("domain cancel-transfer")
	var (
		yes    bool
		dryRun bool
	)
	c := &cobra.Command{
		Use:   "cancel-transfer <domain>",
		Short: "Cancel a pending inbound transfer and refund it",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain cancel-transfer example.com\n" +
			"  porctl domain cancel-transfer example.com --yes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			ok, err := domainConfirmIrreversible(cmd, yes, dryRun, fmt.Sprintf("Cancel the pending transfer for %s and request a refund?", args[0]))
			if err != nil || !ok {
				return err
			}
			res, err := a.client().Domains.CancelTransfer(cmd.Context(), args[0], porkbun.TransferCancelOptions{DryRun: dryRun})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := res.Message
			if human == "" {
				switch {
				case dryRun:
					human = fmt.Sprintf("Dry run: cancellation of %s would succeed", args[0])
				case res.Refunded.Bool() && res.RefundAmount.Int() > 0:
					human = fmt.Sprintf("Cancelled transfer for %s and refunded %s", args[0], porkbunDollars(res.RefundAmount.Int()))
				default:
					human = fmt.Sprintf("Cancelled transfer for %s", args[0])
				}
			}
			return a.success(cmd, human, res)
		},
	}
	f := c.Flags()
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	f.BoolVar(&dryRun, "dry-run", false, "validate without cancelling or refunding")
	return c
}

func (a *App) newDomainUpdateTransferAuthCodeCmd() *cobra.Command {
	registerMutating("domain update-transfer-auth-code")
	var (
		authCode string
		dryRun   bool
	)
	c := &cobra.Command{
		Use:   "update-transfer-auth-code <domain>",
		Short: "Replace the auth code on a stalled inbound transfer",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain update-transfer-auth-code example.com --auth-code 'EPP-CODE'\n" +
			"  porctl domain update-transfer-auth-code example.com --auth-code 'EPP-CODE' --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Domains.UpdateTransferAuthCode(cmd.Context(), args[0], authCode, porkbun.TransferAuthCodeOptions{DryRun: dryRun})
			if err != nil {
				return err
			}
			warnWarnings(cmd, res.Warnings)
			human := res.Message
			if human == "" {
				if dryRun {
					human = fmt.Sprintf("Dry run: auth code replacement for %s would succeed", args[0])
				} else {
					human = fmt.Sprintf("Updated transfer auth code for %s", args[0])
				}
			}
			return a.success(cmd, human, res)
		},
	}
	f := c.Flags()
	f.StringVar(&authCode, "auth-code", "", "replacement authorization code (required)")
	f.BoolVar(&dryRun, "dry-run", false, "validate without storing the new code")
	_ = c.MarkFlagRequired("auth-code")
	return c
}

func domainMapString(m map[string]any) string {
	if len(m) == 0 {
		return ""
	}
	b, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(b)
}

func domainMapStringField(m map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := m[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

func domainContactPhone(c *porkbun.DomainContact) string {
	if c.PhoneCountryCode == "" {
		return c.Phone
	}
	return "+" + c.PhoneCountryCode + " " + c.Phone
}

func domainContactsTable(c *porkbun.DomainContacts) *Table {
	t := &Table{Columns: []string{"ROLE", "NAME", "ORGANIZATION", "EMAIL", "PHONE", "COUNTRY"}}
	add := func(role string, ct *porkbun.DomainContact) {
		if ct == nil {
			return
		}
		name := strings.TrimSpace(ct.FirstName + " " + ct.LastName)
		t.AddRow(role, name, ct.Organization, ct.Email, domainContactPhone(ct), ct.Country)
	}
	add("registrant", c.Registrant)
	add("admin", c.Admin)
	add("tech", c.Tech)
	add("billing", c.Billing)
	return t
}

func domainCheckBulkTable(res *porkbun.BulkCheckResult) *Table {
	t := &Table{Columns: []string{"DOMAIN", "AVAILABLE", "PRICE", "TYPE"}}
	names := make([]string, 0, len(res.Domains))
	for name := range res.Domains {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		d := res.Domains[name]
		price := d.Price
		if price != "" {
			price = "$" + price
		}
		t.AddRow(name, boolStr(d.Available), price, d.Type)
	}
	for _, name := range res.Unresolved {
		t.AddRow(name, "unresolved", "", "")
	}
	for _, inv := range res.Invalid {
		name := domainMapStringField(inv, "domain", "name", "query", "input")
		t.AddRow(name, "invalid", "", domainMapString(inv))
	}
	return t
}

func domainRequirementsTable(req *porkbun.RegistrationRequirements) *Table {
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	maxYears := ""
	if req.MaxRegistrationYears != nil {
		maxYears = strconv.Itoa(req.MaxRegistrationYears.Int())
	}
	t.AddRow("tld", req.TLD)
	t.AddRow("api registerable", boolStr(req.APIRegisterable.Bool()))
	t.AddRow("registration years", strconv.Itoa(req.RegistrationDurationYears.Int()))
	t.AddRow("max registration years", maxYears)
	t.AddRow("whois privacy supported", boolStr(req.WhoisPrivacySupported.Bool()))
	t.AddRow("requires validated address", boolStr(req.RequiresValidatedAddress.Bool()))
	t.AddRow("registrant only", boolStr(req.RegistrantOnly.Bool()))
	t.AddRow("request schema", boolStr(len(req.RequestSchema) > 0))
	t.AddRow("registry requirements", boolStr(len(req.RegistryRequirements) > 0))
	if req.NotAPIRegisterableReason != "" {
		t.AddRow("not api registerable reason", req.NotAPIRegisterableReason)
	}
	return t
}

func domainTransferSetupTable(setup *porkbun.TransferSetupResult) *Table {
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	t.AddRow("domain", setup.Domain)
	t.AddRow("held", strconv.Itoa(setup.Held.Int()))
	t.AddRow("zone ready", strconv.Itoa(setup.ZoneReady.Int()))
	t.AddRow("record count", strconv.Itoa(setup.RecordCount.Int()))
	t.AddRow("dnssec", strconv.Itoa(setup.DNSSEC.Int()))
	t.AddRow("nameservers", strings.Join(setup.PorkbunNameservers, ", "))
	if len(setup.Transfer) > 0 {
		t.AddRow("transfer", domainMapString(setup.Transfer))
	}
	if len(setup.Delegation) > 0 {
		t.AddRow("delegation", domainMapString(setup.Delegation))
	}
	if len(setup.NextStep) > 0 {
		t.AddRow("next step", domainMapString(setup.NextStep))
	}
	return t
}

func domainConfirmIrreversible(cmd *cobra.Command, yes, dryRun bool, prompt string) (bool, error) {
	if dryRun || yes {
		return true, nil
	}
	if !isInteractive() {
		return false, errors.New("refusing to proceed without --yes (non-interactive session)")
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
