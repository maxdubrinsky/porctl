// Command porctl is a command-line client and MCP server for the Porkbun API.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"go.rpc.cafe/porctl/internal/cli"
)

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "0.1.0-dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	root := cli.NewRootCommand(version)
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
