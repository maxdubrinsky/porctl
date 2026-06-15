package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/internal/config"
)

// configTemplate is the commented starter file written by `config init`. It
// documents every key and leaves credentials blank for the user to fill in.
const configTemplate = `# porctl configuration file.
#
# Values here are defaults: any --flag or environment variable (PORKBUN_API_KEY,
# PORKBUN_SECRET_KEY) overrides the matching setting below.
#
# Create an API key pair at https://porkbun.com/account/api and enable API
# access per domain. This file may contain secrets; it is created mode 0600.

# Porkbun API key (env: PORKBUN_API_KEY).
# api_key = ""

# Porkbun secret key (env: PORKBUN_SECRET_KEY).
# secret_key = ""

# Default output format: "table" or "json".
# output = "table"

# Override the API base URL (advanced; usually unset).
# base_url = ""

# Refuse mutating operations when true.
# read_only = false
`

func (a *App) newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect and manage the porctl configuration file",
	}
	cmd.AddCommand(a.newConfigPathCmd(), a.newConfigInitCmd())
	return cmd
}

func (a *App) newConfigPathCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the path of the configuration file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := config.DefaultPath()
			return a.success(cmd, path, map[string]string{"path": path})
		},
	}
}

func (a *App) newConfigInitCmd() *cobra.Command {
	var force bool
	c := &cobra.Command{
		Use:   "init",
		Short: "Write a commented starter configuration file",
		Long: "Write a commented starter configuration file to the default location.\n\n" +
			"The file is created mode 0600 with all keys commented out; edit it to\n" +
			"add your API credentials. Refuses to overwrite an existing file unless\n" +
			"--force is given.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := config.DefaultPath()
			if !force {
				if _, err := os.Stat(path); err == nil {
					return fmt.Errorf("config file already exists at %s (use --force to overwrite)", path)
				} else if !os.IsNotExist(err) {
					return fmt.Errorf("config: stat %s: %w", path, err)
				}
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				return fmt.Errorf("config: create directory for %s: %w", path, err)
			}
			if err := os.WriteFile(path, []byte(configTemplate), 0o600); err != nil {
				return fmt.Errorf("config: write %s: %w", path, err)
			}
			return a.success(cmd,
				fmt.Sprintf("Wrote starter config to %s\nEdit it to add your API credentials.", path),
				map[string]string{"status": "success", "path": path})
		},
	}
	c.Flags().BoolVar(&force, "force", false, "overwrite an existing config file")
	return c
}
