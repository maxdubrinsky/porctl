package cli

import "github.com/spf13/cobra"

func (a *App) newAftermarketCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "aftermarket",
		Short: "Search aftermarket domain listings",
	}
	return cmd
}
