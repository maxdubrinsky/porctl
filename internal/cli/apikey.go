package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newAPIKeyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apikey",
		Short: "Manage API keys and site shares",
	}
	cmd.AddCommand(
		a.newAPIKeySharesCmd(),
		a.newAPIKeyShareCmd(),
		a.newAPIKeyRevokeShareCmd(),
		a.newAPIKeyClaimCmd(),
		a.newAPIKeyRevokeCmd(),
	)
	return cmd
}

func apiKeySharesTable(shares []porkbun.Share) *Table {
	t := &Table{Columns: []string{"ID", "DOMAIN", "SHARED-WITH", "PERMISSIONS", "STATUS", "CREATED", "EXPIRES", "CLAIMED-VIA"}}
	for _, s := range shares {
		t.AddRow(
			strconv.Itoa(s.ID),
			s.Domain,
			s.SharedWith,
			s.Permissions,
			s.Status,
			s.Created,
			dashText(s.Expires),
			dashText(s.ClaimedVia),
		)
	}
	return t
}

func (a *App) newAPIKeySharesCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "shares",
		Aliases: []string{"list", "ls"},
		Short:   "List site shares on the account",
		Args:    cobra.NoArgs,
		Example: "  porctl apikey shares\n  porctl apikey shares -o json",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			shares, err := a.client().APIKey.Shares(cmd.Context())
			if err != nil {
				return err
			}
			return a.emit(cmd, shares, apiKeySharesTable(shares), "No site shares found.")
		},
	}
}

func (a *App) newAPIKeyShareCmd() *cobra.Command {
	registerMutating("apikey share")
	var in porkbun.ShareInput
	c := &cobra.Command{
		Use:   "share <domain>",
		Short: "Start sharing a domain's website with someone",
		Long: "Start sharing one domain's website with another person. Nothing is granted\n" +
			"until the account holder opens the returned approve URL on porkbun.com and\n" +
			"approves the share.",
		Args: cobra.ExactArgs(1),
		Example: "  porctl apikey share example.com --with Sarah\n" +
			"  porctl apikey share example.com --with Sarah --claim-hours 48 --access-hours 72",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			in.Domain = args[0]
			res, err := a.client().APIKey.Share(cmd.Context(), in)
			if err != nil {
				return err
			}
			payload := map[string]any{
				"status":     "success",
				"shareId":    res.ShareID,
				"domain":     firstNonEmpty(res.Domain, in.Domain),
				"sharedWith": firstNonEmpty(res.SharedWith, in.SharedWith),
				"approveUrl": res.ApproveURL,
				"expires":    res.Expires,
			}
			if res.AccessHours != nil {
				payload["accessHours"] = *res.AccessHours
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			human := fmt.Sprintf("Share %d created for %s with %s\nApprove it at: %s", res.ShareID, in.Domain, in.SharedWith, res.ApproveURL)
			if in.DryRun {
				human = fmt.Sprintf("Dry run: share for %s with %s validated", in.Domain, in.SharedWith)
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.StringVar(&in.SharedWith, "with", "", "who the share is for, e.g. Sarah (required)")
	f.IntVar(&in.ClaimHours, "claim-hours", 0, "hours the share link works after approval (default 24)")
	f.IntVar(&in.AccessHours, "access-hours", 0, "hours the access lasts from claim (default: until revoked)")
	f.BoolVar(&in.DryRun, "dry-run", false, "validate the request without creating a share")
	_ = c.MarkFlagRequired("with")
	return c
}

func (a *App) newAPIKeyRevokeShareCmd() *cobra.Command {
	registerMutating("apikey revoke-share")
	var (
		dryRun bool
		yes    bool
	)
	c := &cobra.Command{
		Use:     "revoke-share <id>",
		Aliases: []string{"unshare"},
		Short:   "Revoke a site share by ID",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl apikey revoke-share 7\n  porctl apikey revoke-share 7 --yes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid share id %q: must be an integer", args[0])
			}
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to revoke a share without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Revoke site share %d?", id))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().APIKey.RevokeShare(cmd.Context(), id, dryRun)
			if err != nil {
				return err
			}
			payload := map[string]any{"status": "success", "id": firstNonZero(res.ID, id)}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			human := fmt.Sprintf("Revoked site share %d", firstNonZero(res.ID, id))
			if dryRun {
				human = fmt.Sprintf("Dry run: site share %d can be revoked", id)
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.BoolVar(&dryRun, "dry-run", false, "check the request without revoking the share")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newAPIKeyClaimCmd() *cobra.Command {
	registerMutating("apikey claim")
	return &cobra.Command{
		Use:   "claim <share-token>",
		Short: "Claim a site share and receive a site-scoped API key pair",
		Long: "Claim a site share using the token from the share link or handoff prompt.\n\n" +
			"No credentials are needed. The response contains a new API key pair limited\n" +
			"to the shared domain; the secret is shown only once, so store it immediately.",
		Args:    cobra.ExactArgs(1),
		Example: "  porctl apikey claim <share-token>\n  porctl apikey claim <share-token> -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := a.client().APIKey.Claim(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			payload := map[string]any{
				"status":       "success",
				"apikey":       res.APIKey,
				"secretapikey": res.SecretAPIKey,
				"domain":       res.Domain,
				"permissions":  res.Permissions,
				"product":      res.Product,
			}
			if res.AccessUntil != nil {
				payload["accessUntil"] = *res.AccessUntil
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			lines := []string{
				fmt.Sprintf("Claimed site share for %s", res.Domain),
				"API key:      " + res.APIKey,
				"Secret key:   " + res.SecretAPIKey,
			}
			if res.Permissions != "" {
				lines = append(lines, "Permissions:  "+res.Permissions)
			}
			if res.Product != "" {
				lines = append(lines, "Product:      "+res.Product)
			}
			if res.AccessUntil != nil {
				lines = append(lines, "Access until: "+*res.AccessUntil)
			}
			return a.success(cmd, strings.Join(lines, "\n"), payload)
		},
	}
}

func (a *App) newAPIKeyRevokeCmd() *cobra.Command {
	registerMutating("apikey revoke")
	var (
		dryRun bool
		yes    bool
	)
	c := &cobra.Command{
		Use:   "revoke",
		Short: "Permanently revoke the API key making this call",
		Long: "Permanently revoke the API key used for this call. A key can only revoke\n" +
			"itself. The key stops working within a few seconds and cannot be restored.",
		Args:    cobra.NoArgs,
		Example: "  porctl apikey revoke --yes\n  porctl apikey revoke --dry-run --yes",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to revoke without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, "Permanently revoke the API key making this call?")
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			res, err := a.client().APIKey.Revoke(cmd.Context(), dryRun)
			if err != nil {
				return err
			}
			payload := map[string]any{"status": "success", "revoked": res.Revoked}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			human := fmt.Sprintf("Revoked API key %s", res.Revoked.APIKey)
			if res.Revoked.Title != "" {
				human = fmt.Sprintf("Revoked API key %s (%s)", res.Revoked.APIKey, res.Revoked.Title)
			}
			if dryRun {
				human = "Dry run: " + human
			}
			if res.Revoked.APIKey == "" && res.Message != "" {
				human = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
	f := c.Flags()
	f.BoolVar(&dryRun, "dry-run", false, "check the request without revoking the key")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}
