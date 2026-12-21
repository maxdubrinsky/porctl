package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newDNSCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dns",
		Short: "Manage DNS records",
	}
	cmd.AddCommand(
		a.newDNSListCmd(),
		a.newDNSGetCmd(),
		a.newDNSCreateCmd(),
		a.newDNSUpdateCmd(),
		a.newDNSEditCmd(),
		a.newDNSDeleteCmd(),
		a.newDNSHistoryCmd(),
		a.newDNSDiffCmd(),
		a.newDNSPreflightCmd(),
		a.newDNSScanCmd(),
		a.newDNSImportCmd(),
		a.newDNSRestoreCmd(),
	)
	return cmd
}

func dnsTable(recs []porkbun.Record) *Table {
	t := &Table{Columns: []string{"ID", "TYPE", "NAME", "CONTENT", "TTL", "PRIO"}}
	for _, r := range recs {
		prio := "-"
		if r.Prio != 0 {
			prio = strconv.Itoa(r.Prio.Int())
		}
		t.AddRow(r.ID, r.Type, r.Name, r.Content, strconv.Itoa(r.TTL.Int()), prio)
	}
	return t
}

func (a *App) newDNSListCmd() *cobra.Command {
	var typ, name string
	c := &cobra.Command{
		Use:     "list <domain>",
		Aliases: []string{"ls"},
		Short:   "List DNS records for a domain",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl dns list example.com\n  porctl dns list example.com --type A\n  porctl dns list example.com -t MX -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			recs, err := a.client().DNS.List(cmd.Context(), domain)
			if err != nil {
				return err
			}
			out := make([]porkbun.Record, 0, len(recs))
			for _, r := range recs {
				if typ != "" && !strings.EqualFold(r.Type, typ) {
					continue
				}
				if name != "" && !matchesName(r.Name, name, domain) {
					continue
				}
				out = append(out, r)
			}
			return a.emit(cmd, out, dnsTable(out), "No DNS records found.")
		},
	}
	c.Flags().StringVarP(&typ, "type", "t", "", "filter by record type (A, AAAA, CNAME, MX, TXT, ...)")
	c.Flags().StringVarP(&name, "name", "n", "", `filter by subdomain (e.g. www, @, *)`)
	return c
}

func (a *App) newDNSGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <domain> <id>",
		Short: "Show a single DNS record by ID",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			rec, err := a.client().DNS.Get(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			return a.emit(cmd, rec, dnsTable([]porkbun.Record{*rec}), "")
		},
	}
}

func (a *App) newDNSCreateCmd() *cobra.Command {
	var (
		in   porkbun.RecordInput
		prio int
	)
	c := &cobra.Command{
		Use:   "create <domain>",
		Short: "Create a DNS record",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl dns create example.com --type A --name www --content 1.2.3.4\n" +
			"  porctl dns create example.com -t MX --content mail.example.com --prio 10\n" +
			"  porctl dns create example.com -t TXT --content \"v=spf1 -all\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			in.Name = normalizeName(in.Name)
			if cmd.Flags().Changed("prio") {
				in.Prio = &prio
			}
			id, warnings, err := a.client().DNS.Create(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Created DNS record %s", id),
				withWarnings(map[string]any{"status": "success", "id": id}, warnings))
		},
	}
	f := c.Flags()
	f.StringVarP(&in.Type, "type", "t", "", "record type (required): A, AAAA, CNAME, MX, TXT, NS, ALIAS, SRV, TLSA, CAA, SSHFP, HTTPS, SVCB, DS, SMIMEA, OPENPGPKEY")
	f.StringVar(&in.Content, "content", "", "record content / value (required)")
	f.StringVarP(&in.Name, "name", "n", "", `subdomain (default: apex); "www", "*", or "@" for apex`)
	f.IntVar(&in.TTL, "ttl", 0, "TTL in seconds (default: account minimum, ~600)")
	f.IntVar(&prio, "prio", 0, "priority (MX / SRV records)")
	f.StringVar(&in.Notes, "notes", "", "private note stored with the record")
	_ = c.MarkFlagRequired("type")
	_ = c.MarkFlagRequired("content")
	return c
}

func (a *App) newDNSUpdateCmd() *cobra.Command {
	var (
		typ, content, name, notes string
		ttl, prio                 int
	)
	c := &cobra.Command{
		Use:   "update <domain> <id>",
		Short: "Update a DNS record by ID (only the flags you pass are changed)",
		Args:  cobra.ExactArgs(2),
		Example: "  porctl dns update example.com 123456 --content 5.6.7.8\n" +
			"  porctl dns update example.com 123456 --ttl 3600",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain, id := args[0], args[1]
			client := a.client()

			// Fetch the current record so unspecified fields are preserved —
			// the API's edit endpoint requires the full record.
			cur, err := client.DNS.Get(cmd.Context(), domain, id)
			if err != nil {
				return err
			}
			in := porkbun.RecordInput{
				Type:    cur.Type,
				Content: cur.Content,
				Name:    subdomainOf(cur.Name, domain),
				TTL:     cur.TTL.Int(),
				Notes:   cur.Notes,
			}
			if cur.Prio != 0 {
				p := cur.Prio.Int()
				in.Prio = &p
			}

			f := cmd.Flags()
			if f.Changed("type") {
				in.Type = typ
			}
			if f.Changed("content") {
				in.Content = content
			}
			if f.Changed("name") {
				in.Name = normalizeName(name)
			}
			if f.Changed("ttl") {
				in.TTL = ttl
			}
			if f.Changed("prio") {
				in.Prio = &prio
			}
			if f.Changed("notes") {
				in.Notes = notes
			}

			warnings, err := client.DNS.Edit(cmd.Context(), domain, id, in)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Updated DNS record %s", id),
				withWarnings(map[string]any{"status": "success", "id": id}, warnings))
		},
	}
	f := c.Flags()
	f.StringVarP(&typ, "type", "t", "", "record type")
	f.StringVar(&content, "content", "", "record content / value")
	f.StringVarP(&name, "name", "n", "", "subdomain")
	f.IntVar(&ttl, "ttl", 0, "TTL in seconds")
	f.IntVar(&prio, "prio", 0, "priority (MX / SRV)")
	f.StringVar(&notes, "notes", "", "private note")
	return c
}

func (a *App) newDNSDeleteCmd() *cobra.Command {
	var yes bool
	c := &cobra.Command{
		Use:     "delete <domain> <id>",
		Aliases: []string{"rm"},
		Short:   "Delete a DNS record by ID",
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
				ok, err := confirm(cmd, fmt.Sprintf("Delete DNS record %s on %s?", id, domain))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			warnings, err := a.client().DNS.Delete(cmd.Context(), domain, id)
			if err != nil {
				return err
			}
			warnWarnings(cmd, warnings)
			return a.success(cmd,
				fmt.Sprintf("Deleted DNS record %s", id),
				withWarnings(map[string]any{"status": "success", "id": id}, warnings))
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
