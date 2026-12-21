package cli

import "github.com/spf13/cobra"

func (a *App) newCloseoutCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "closeout",
		Short: "Search and buy expired-domain closeouts",
	}
	return cmd
}
