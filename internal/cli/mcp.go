package cli

import (
	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/internal/mcpserver"
)

func (a *App) newMCPCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run the Model Context Protocol server (stdio)",
		Long: "Run an MCP server over stdio, exposing read-only Porkbun tools\n" +
			"(ping, pricing, domain list/check, nameservers, DNS list/get, SSL).\n\n" +
			"Configure your MCP client to launch `porctl mcp` with PORKBUN_API_KEY\n" +
			"and PORKBUN_SECRET_KEY set in its environment.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			return mcpserver.Serve(cmd.Context(), a.client(), a.version)
		},
	}
}
