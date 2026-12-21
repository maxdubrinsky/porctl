package cli

import "github.com/spf13/cobra"

func (a *App) newCloudflareCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cloudflare",
		Short: "Manage Cloudflare zone moves and records",
	}
	return cmd
}
