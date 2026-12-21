package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

func (a *App) newPingCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ping",
		Short: "Verify credentials and show your public IP",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, err := a.client().Ping(cmd.Context())
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"FIELD", "VALUE"}}
			tbl.AddRow("public ip", res.YourIP)
			tbl.AddRow("credentials valid", boolStr(res.CredentialsValid))
			if res.Account != "" {
				tbl.AddRow("account", res.Account)
			}
			if len(res.Scopes) > 0 {
				tbl.AddRow("scopes", strings.Join(res.Scopes, ", "))
			}
			if len(res.Domains) > 0 {
				tbl.AddRow("domains", strings.Join(res.Domains, ", "))
			}
			return a.emit(cmd, res, tbl, "")
		},
	}
}
