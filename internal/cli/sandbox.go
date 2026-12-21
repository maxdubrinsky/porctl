package cli

import "github.com/spf13/cobra"

func (a *App) newSandboxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sandbox",
		Short: "Use the API sandbox and mock server",
	}
	return cmd
}
