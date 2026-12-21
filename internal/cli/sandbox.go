package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (a *App) newSandboxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sandbox",
		Short: "Use the API sandbox and mock server",
	}
	cmd.AddCommand(
		a.newSandboxResetCmd(),
		a.newSandboxTopupCmd(),
		a.newSandboxTriggerWebhookCmd(),
		a.newSandboxMockCmd(),
		a.newSandboxMockGetCmd(),
	)
	return cmd
}

func (a *App) newSandboxResetCmd() *cobra.Command {
	registerMutating("sandbox reset")
	var yes bool
	c := &cobra.Command{
		Use:   "reset",
		Short: "Reset the sandbox account to a clean slate",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			ok, err := requireActionConfirm(cmd, yes, "Reset the sandbox account? This wipes sandbox domains, DNS, orders, and credit.")
			if err != nil || !ok {
				return err
			}
			res, err := a.client().Sandbox.Reset(cmd.Context())
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Sandbox reset: %d domains cleared, balance %s", res.DomainsCleared, porkbunDollars(res.Balance)),
				res)
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newSandboxTopupCmd() *cobra.Command {
	registerMutating("sandbox topup")
	return &cobra.Command{
		Use:   "topup [cents]",
		Short: "Add fake credit to the sandbox account",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			amount := 0
			if len(args) == 1 {
				n, err := strconv.Atoi(args[0])
				if err != nil || n < 0 {
					return fmt.Errorf("invalid amount %q: want a non-negative number of cents", args[0])
				}
				amount = n
			}
			res, err := a.client().Sandbox.Topup(cmd.Context(), amount)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Sandbox top-up: granted %s, balance %s", porkbunDollars(res.Granted), porkbunDollars(res.Balance)),
				res)
		},
	}
}

func (a *App) newSandboxTriggerWebhookCmd() *cobra.Command {
	registerMutating("sandbox trigger-webhook")
	var domain string
	c := &cobra.Command{
		Use:   "trigger-webhook <eventType>",
		Short: "Fire a sample webhook event",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Sandbox.TriggerWebhook(cmd.Context(), args[0], domain)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Enqueued %s webhook event for %d endpoints", res.Event, res.EndpointsRegistered),
				res)
		},
	}
	c.Flags().StringVar(&domain, "domain", "", "domain used in the sample payload (default example.com)")
	return c
}

func (a *App) newSandboxMockCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mock",
		Short: "List mockable endpoints on the mock server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := a.client().Sandbox.MockList(cmd.Context())
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"METHOD", "PATH", "SUMMARY", "MOCK URL"}}
			for _, ep := range dir.Endpoints {
				tbl.AddRow(ep.Method, ep.Path, ep.Summary, ep.MockURL)
			}
			return a.emit(cmd, dir, tbl, "No mockable endpoints found.")
		},
	}
}

func (a *App) newSandboxMockGetCmd() *cobra.Command {
	var errorShape bool
	c := &cobra.Command{
		Use:   "mock-get <path>",
		Short: "Fetch an example response from the mock server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			status := ""
			if errorShape {
				status = "error"
			}
			out, err := a.client().Sandbox.MockGet(cmd.Context(), args[0], status)
			if err != nil {
				return err
			}
			if _, err := parseFormat(a.output); err != nil {
				return err
			}
			return renderJSON(cmd.OutOrStdout(), out)
		},
	}
	c.Flags().BoolVar(&errorShape, "error", false, "return the error-response shape")
	return c
}
