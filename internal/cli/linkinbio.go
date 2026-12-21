package cli

import "github.com/spf13/cobra"

func (a *App) newLinkInBioCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "linkinbio",
		Short: "Manage Link in Bio pages",
	}
	return cmd
}
