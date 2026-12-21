package cli

import "github.com/spf13/cobra"

func (a *App) newEmailCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "email",
		Short: "Manage email mailboxes and forwards",
	}
	return cmd
}
