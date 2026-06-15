package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func (a *App) newDomainGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <domain>",
		Short: "Show metadata for a single domain",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl domain get example.com\n" +
			"  porctl domain get example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			d, err := a.client().Domains.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"DOMAIN", "STATUS", "EXPIRES", "AUTO-RENEW", "WHOIS-PRIV", "LOCK", "API"}}
			tbl.AddRow(
				d.Domain,
				d.Status,
				dateOnly(d.ExpireDate),
				boolStr(d.AutoRenew.Bool()),
				boolStr(d.WhoisPrivacy.Bool()),
				boolStr(d.SecurityLock.Bool()),
				boolStr(d.APIAccess.Bool()),
			)
			return a.emit(cmd, d, tbl, "")
		},
	}
}

func (a *App) newDomainAutoRenewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "autorenew <domain> <on|off>",
		Short: "Turn auto-renew on or off for a domain",
		Args:  cobra.ExactArgs(2),
		Example: "  porctl domain autorenew example.com on\n" +
			"  porctl domain autorenew example.com off",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]
			setting := strings.ToLower(args[1])
			var enabled bool
			switch setting {
			case "on":
				enabled = true
			case "off":
				enabled = false
			default:
				return fmt.Errorf("invalid setting %q: want \"on\" or \"off\"", args[1])
			}
			if err := a.client().Domains.SetAutoRenew(cmd.Context(), domain, enabled); err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Set auto-renew %s for %s", setting, domain),
				map[string]any{"status": "success", "domain": domain, "autoRenew": enabled})
		},
	}
}
