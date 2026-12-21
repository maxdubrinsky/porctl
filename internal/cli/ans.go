package cli

import "github.com/spf13/cobra"

func (a *App) newANSCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ans",
		Short: "Manage AI agents and the agent naming service",
	}
	return cmd
}
