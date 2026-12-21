// Package cli implements the porctl command-line interface on top of the
// porkbun SDK.
package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/internal/config"
	"go.rpc.cafe/porctl/porkbun"
)

// mutatingCommands lists the "<parent> <name>" of every command that changes
// Porkbun state. Read-only mode (--read-only / PORCTL_READONLY) refuses these.
// Keep this in sync when adding commands that write.
var mutatingCommands = map[string]bool{
	"dns create":       true,
	"dns update":       true,
	"dns edit":         true,
	"dns delete":       true,
	"ns set":           true,
	"glue set":         true,
	"glue update":      true,
	"glue delete":      true,
	"forward add":      true,
	"forward delete":   true,
	"dnssec add":       true,
	"dnssec delete":    true,
	"domain autorenew": true,
}

func registerMutating(names ...string) {
	for _, n := range names {
		mutatingCommands[n] = true
	}
}

// App holds resolved global configuration shared by every subcommand.
type App struct {
	apiKey    string
	secretKey string
	baseURL   string
	output    string
	ipv4      bool
	readOnly  bool
	timeout   time.Duration
	version   string
	cfg       *config.Config
}

// NewRootCommand builds the porctl command tree.
func NewRootCommand(version string) *cobra.Command {
	app := &App{version: version}
	cfg, _ := config.Load(config.DefaultPath()) // a bad/missing config never blocks the CLI
	if cfg == nil {
		cfg = &config.Config{}
	}
	app.cfg = cfg

	root := &cobra.Command{
		Use:   "porctl",
		Short: "Manage Porkbun domains, DNS, and more from the command line",
		Long: "porctl is a fast, scriptable client for the Porkbun API.\n\n" +
			"Credentials come from --api-key/--secret-key, the PORKBUN_API_KEY and\n" +
			"PORKBUN_SECRET_KEY environment variables, or ~/.config/porctl/config.toml\n" +
			"(in that order). Create a key pair at https://porkbun.com/account/api and\n" +
			"enable API access per domain.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// Config values act as defaults beneath any flag the user set.
			if !cmd.Flags().Changed("output") && app.cfg.Output != "" {
				app.output = app.cfg.Output
			}
			if !cmd.Flags().Changed("base-url") && app.cfg.BaseURL != "" {
				app.baseURL = app.cfg.BaseURL
			}
			if !cmd.Flags().Changed("read-only") && app.cfg.ReadOnly {
				app.readOnly = true
			}
			if _, ok := os.LookupEnv("PORCTL_READONLY"); ok {
				app.readOnly = true
			}
			if app.readOnly && mutatingCommands[commandKey(cmd)] {
				return errors.New("read-only mode is active (--read-only / PORCTL_READONLY / config): refusing to make changes")
			}
			return nil
		},
	}

	pf := root.PersistentFlags()
	pf.StringVar(&app.apiKey, "api-key", "", "Porkbun API key (env: PORKBUN_API_KEY)")
	pf.StringVar(&app.secretKey, "secret-key", "", "Porkbun secret key (env: PORKBUN_SECRET_KEY)")
	pf.StringVarP(&app.output, "output", "o", "table", "output format: table|json")
	pf.StringVar(&app.baseURL, "base-url", "", "override the API base URL")
	pf.BoolVar(&app.ipv4, "ipv4", false, "use the IPv4-only API host")
	pf.BoolVar(&app.readOnly, "read-only", false, "refuse all mutating operations (env: PORCTL_READONLY)")
	pf.DurationVar(&app.timeout, "timeout", 30*time.Second, "request timeout")

	root.AddCommand(
		app.newPingCmd(),
		app.newPricingCmd(),
		app.newDomainCmd(),
		app.newNSCmd(),
		app.newDNSCmd(),
		app.newDNSSECCmd(),
		app.newForwardCmd(),
		app.newGlueCmd(),
		app.newSSLCmd(),
		app.newAccountCmd(),
		app.newWebhookCmd(),
		app.newCloudflareCmd(),
		app.newHostingCmd(),
		app.newLinkInBioCmd(),
		app.newANSCmd(),
		app.newEmailCmd(),
		app.newAPIKeyCmd(),
		app.newCloseoutCmd(),
		app.newAftermarketCmd(),
		app.newSandboxCmd(),
		app.newConfigCmd(),
		app.newMCPCmd(),
	)
	return root
}

// commandKey renders a command as "<parent> <name>" (or just "<name>" for a
// top-level command), matching the keys in mutatingCommands.
func commandKey(cmd *cobra.Command) string {
	if p := cmd.Parent(); p != nil && p.Name() != "porctl" {
		return p.Name() + " " + cmd.Name()
	}
	return cmd.Name()
}

func (a *App) resolveCreds() (key, secret string) {
	key = firstNonEmpty(a.apiKey, os.Getenv("PORKBUN_API_KEY"), a.cfg.APIKey)
	secret = firstNonEmpty(a.secretKey, os.Getenv("PORKBUN_SECRET_KEY"), os.Getenv("PORKBUN_SECRET_API_KEY"), a.cfg.SecretKey)
	return key, secret
}

// client builds an API client from resolved configuration.
func (a *App) client() *porkbun.Client {
	key, secret := a.resolveCreds()
	opts := []porkbun.Option{porkbun.WithTimeout(a.timeout)}
	if a.baseURL != "" {
		opts = append(opts, porkbun.WithBaseURL(a.baseURL))
	}
	if a.ipv4 {
		opts = append(opts, porkbun.WithIPv4())
	}
	if a.version != "" {
		opts = append(opts, porkbun.WithUserAgent("porctl/"+a.version+" (+https://github.com/maxdubrinsky/porctl)"))
	}
	return porkbun.NewClient(key, secret, opts...)
}

// requireCreds returns a friendly error when credentials are not configured.
// Call it at the top of RunE for endpoints that require authentication.
func (a *App) requireCreds() error {
	key, secret := a.resolveCreds()
	if key == "" || secret == "" {
		return fmt.Errorf("missing credentials: set PORKBUN_API_KEY and PORKBUN_SECRET_KEY " +
			"(or pass --api-key/--secret-key, or run `porctl config init`)\ncreate a key pair at " +
			"https://porkbun.com/account/api and enable API access for the domain")
	}
	return nil
}

// emit renders a result either as a table (default) or JSON.
func (a *App) emit(cmd *cobra.Command, jsonValue any, table *Table, emptyMsg string) error {
	format, err := parseFormat(a.output)
	if err != nil {
		return err
	}
	if format == formatJSON {
		return renderJSON(cmd.OutOrStdout(), jsonValue)
	}
	renderTable(cmd.OutOrStdout(), table, emptyMsg)
	return nil
}

// success reports the result of a mutating command: a human line (with a green
// check on a color terminal) in table mode, or a JSON payload in JSON mode.
func (a *App) success(cmd *cobra.Command, human string, payload any) error {
	format, err := parseFormat(a.output)
	if err != nil {
		return err
	}
	if format == formatJSON {
		if payload == nil {
			payload = map[string]string{"status": "success"}
		}
		return renderJSON(cmd.OutOrStdout(), payload)
	}
	if colorOn {
		human = styleOK.Render("✓") + " " + human
	}
	fmt.Fprintln(cmd.OutOrStdout(), human)
	return nil
}

func warnWarnings(cmd *cobra.Command, warnings []string) {
	for _, w := range warnings {
		fmt.Fprintln(cmd.ErrOrStderr(), paint(styleWarn, "warning:")+" "+w)
	}
}

func withWarnings(payload map[string]any, warnings []string) map[string]any {
	if len(warnings) > 0 {
		payload["warnings"] = warnings
	}
	return payload
}
