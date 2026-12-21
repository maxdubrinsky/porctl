package cli

import "github.com/spf13/cobra"

func (a *App) newHostingCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hosting",
		Short: "Manage website hosting",
	}
	return cmd
}
