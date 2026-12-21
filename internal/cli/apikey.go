package cli

import "github.com/spf13/cobra"

func (a *App) newAPIKeyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apikey",
		Short: "Manage API keys and site shares",
	}
	return cmd
}
