package cli

import "github.com/spf13/cobra"

func (a *App) newWebhookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "Manage webhook endpoints and deliveries",
	}
	return cmd
}
