package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newWebhookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "Manage webhook endpoints and deliveries",
	}
	cmd.AddCommand(
		a.newWebhookListCmd(),
		a.newWebhookGetCmd(),
		a.newWebhookCreateCmd(),
		a.newWebhookUpdateCmd(),
		a.newWebhookDeleteCmd(),
		a.newWebhookRotateSecretCmd(),
		a.newWebhookTestCmd(),
		a.newWebhookResendCmd(),
		a.newWebhookDeliveriesCmd(),
		a.newWebhookDeliveryCmd(),
		a.newWebhookEventTypesCmd(),
	)
	return cmd
}

func webhookIDArg(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid id %q: want a number", s)
	}
	return id, nil
}

func webhookEndpointsTable(endpoints []porkbun.WebhookEndpoint) *Table {
	t := &Table{Columns: []string{"ID", "URL", "STATUS", "EVENTS", "FAILURES", "LAST-SUCCESS", "LAST-ERROR"}}
	for _, e := range endpoints {
		events := strings.Join(e.Events, ",")
		if events == "" {
			events = "-"
		}
		lastSuccess := e.LastSuccessDate
		if lastSuccess == "" {
			lastSuccess = "-"
		}
		lastError := e.LastError
		if lastError == "" {
			lastError = "-"
		}
		t.AddRow(
			strconv.Itoa(e.ID),
			e.URL,
			e.Status,
			events,
			strconv.Itoa(e.ConsecutiveFailures),
			lastSuccess,
			lastError,
		)
	}
	return t
}

func webhookDeliveriesTable(deliveries []porkbun.WebhookDelivery) *Table {
	t := &Table{Columns: []string{"ID", "ENDPOINT", "EVENT", "STATUS", "ATTEMPTS", "MAX", "HTTP", "CREATED"}}
	for _, d := range deliveries {
		httpStatus := "-"
		if d.HTTPStatus > 0 {
			httpStatus = strconv.Itoa(d.HTTPStatus)
		}
		created := d.CreateDate
		if created == "" {
			created = "-"
		}
		t.AddRow(
			strconv.Itoa(d.ID),
			strconv.Itoa(d.EndpointID),
			d.EventType,
			d.Status,
			strconv.Itoa(d.Attempts),
			strconv.Itoa(d.MaxAttempts),
			httpStatus,
			created,
		)
	}
	return t
}

func webhookDeliveryTable(d *porkbun.WebhookDelivery) *Table {
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	t.AddRow("id", strconv.Itoa(d.ID))
	t.AddRow("endpoint", strconv.Itoa(d.EndpointID))
	t.AddRow("event type", d.EventType)
	t.AddRow("event id", d.EventID)
	t.AddRow("status", d.Status)
	t.AddRow("attempts", fmt.Sprintf("%d/%d", d.Attempts, d.MaxAttempts))
	if d.HTTPStatus > 0 {
		t.AddRow("http status", strconv.Itoa(d.HTTPStatus))
	}
	if d.LastError != "" {
		t.AddRow("last error", d.LastError)
	}
	if d.CreateDate != "" {
		t.AddRow("created", d.CreateDate)
	}
	if d.DeliveredDate != "" {
		t.AddRow("delivered", d.DeliveredDate)
	}
	if d.NextAttemptAt != "" {
		t.AddRow("next attempt", d.NextAttemptAt)
	}
	if len(d.Payload) > 0 {
		if b, err := json.Marshal(d.Payload); err == nil {
			t.AddRow("payload", string(b))
		}
	}
	return t
}

func (a *App) newWebhookListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List webhook endpoints",
		Args:    cobra.NoArgs,
		Example: "  porctl webhook list\n  porctl webhook list -o json",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			endpoints, err := a.client().Webhook.List(cmd.Context())
			if err != nil {
				return err
			}
			return a.emit(cmd, endpoints, webhookEndpointsTable(endpoints), "No webhook endpoints found.")
		},
	}
}

func (a *App) newWebhookGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Show a webhook endpoint by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := webhookIDArg(args[0])
			if err != nil {
				return err
			}
			ep, err := a.client().Webhook.Get(cmd.Context(), id)
			if err != nil {
				return err
			}
			return a.emit(cmd, ep, webhookEndpointsTable([]porkbun.WebhookEndpoint{*ep}), "")
		},
	}
}

func (a *App) newWebhookCreateCmd() *cobra.Command {
	registerMutating("webhook create")
	var (
		url    string
		events []string
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Register a webhook endpoint",
		Args:  cobra.NoArgs,
		Example: "  porctl webhook create --url https://example.com/porkbun/webhook\n" +
			"  porctl webhook create --url https://example.com/hook --events domain.registered --events 'dns.*'",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			ep, err := a.client().Webhook.Create(cmd.Context(), porkbun.WebhookCreateInput{
				URL:    url,
				Events: events,
			})
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Created webhook endpoint %d (secret: %s)", ep.ID, ep.Secret),
				map[string]any{"status": "success", "endpoint": ep})
		},
	}
	f := c.Flags()
	f.StringVar(&url, "url", "", "HTTPS endpoint URL (required)")
	f.StringSliceVar(&events, "events", nil, `event types to subscribe to (default: all; wildcards like "dns.*" allowed)`)
	_ = c.MarkFlagRequired("url")
	return c
}

func (a *App) newWebhookUpdateCmd() *cobra.Command {
	registerMutating("webhook update")
	var (
		url    string
		events []string
		status string
	)
	c := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a webhook endpoint (only the flags you pass are changed)",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl webhook update 42 --status DISABLED\n" +
			"  porctl webhook update 42 --url https://example.com/hook --events 'dns.*'",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := webhookIDArg(args[0])
			if err != nil {
				return err
			}
			in := porkbun.WebhookUpdateInput{URL: url, Status: strings.ToUpper(status)}
			if in.Status != "" && in.Status != "ACTIVE" && in.Status != "DISABLED" {
				return fmt.Errorf("invalid status %q: want ACTIVE or DISABLED", status)
			}
			if cmd.Flags().Changed("events") {
				in.Events = events
			}
			ep, err := a.client().Webhook.Update(cmd.Context(), id, in)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Updated webhook endpoint %d", ep.ID),
				map[string]any{"status": "success", "endpoint": ep})
		},
	}
	f := c.Flags()
	f.StringVar(&url, "url", "", "replacement HTTPS endpoint URL")
	f.StringSliceVar(&events, "events", nil, "replacement event subscription list")
	f.StringVar(&status, "status", "", "endpoint status: ACTIVE or DISABLED")
	return c
}

func (a *App) newWebhookDeleteCmd() *cobra.Command {
	registerMutating("webhook delete")
	var yes bool
	c := &cobra.Command{
		Use:     "delete <id>",
		Aliases: []string{"rm"},
		Short:   "Delete a webhook endpoint",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := webhookIDArg(args[0])
			if err != nil {
				return err
			}
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to delete without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Delete webhook endpoint %d?", id))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			if err := a.client().Webhook.Delete(cmd.Context(), id); err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Deleted webhook endpoint %d", id),
				map[string]any{"status": "success", "id": id})
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newWebhookRotateSecretCmd() *cobra.Command {
	registerMutating("webhook rotate-secret")
	var yes bool
	c := &cobra.Command{
		Use:   "rotate-secret <id>",
		Short: "Generate a new signing secret for a webhook endpoint",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := webhookIDArg(args[0])
			if err != nil {
				return err
			}
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to rotate the signing secret without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Rotate the signing secret for webhook endpoint %d? Deliveries will be signed with the new secret immediately.", id))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			ep, err := a.client().Webhook.RotateSecret(cmd.Context(), id)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Rotated signing secret for webhook endpoint %d: %s", ep.ID, ep.Secret),
				map[string]any{"status": "success", "endpoint": ep})
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

func (a *App) newWebhookTestCmd() *cobra.Command {
	registerMutating("webhook test")
	return &cobra.Command{
		Use:   "test <id>",
		Short: "Send a test event to a webhook endpoint",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := webhookIDArg(args[0])
			if err != nil {
				return err
			}
			res, err := a.client().Webhook.Test(cmd.Context(), id)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Queued test event for webhook endpoint %d", id)
			if res.EventID != "" {
				human += fmt.Sprintf(" (event %s)", res.EventID)
			}
			payload := map[string]any{
				"status":  "success",
				"id":      id,
				"eventId": res.EventID,
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
}

func (a *App) newWebhookResendCmd() *cobra.Command {
	registerMutating("webhook resend")
	return &cobra.Command{
		Use:   "resend <delivery-id>",
		Short: "Re-queue a past webhook delivery",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := webhookIDArg(args[0])
			if err != nil {
				return err
			}
			res, err := a.client().Webhook.Resend(cmd.Context(), id)
			if err != nil {
				return err
			}
			human := fmt.Sprintf("Re-queued webhook delivery %d", id)
			if res.Delivery != nil && res.Delivery.ID != 0 {
				human += fmt.Sprintf(" as delivery %d", res.Delivery.ID)
			}
			payload := map[string]any{
				"status":   "success",
				"delivery": res.Delivery,
			}
			if res.Message != "" {
				payload["message"] = res.Message
			}
			return a.success(cmd, human, payload)
		},
	}
}

func (a *App) newWebhookDeliveriesCmd() *cobra.Command {
	var in porkbun.WebhookDeliveriesInput
	c := &cobra.Command{
		Use:     "deliveries",
		Aliases: []string{"delivery-list"},
		Short:   "List recent webhook delivery attempts",
		Args:    cobra.NoArgs,
		Example: "  porctl webhook deliveries\n" +
			"  porctl webhook deliveries --endpoint-id 42 --status FAILED --limit 20",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			res, err := a.client().Webhook.Deliveries(cmd.Context(), in)
			if err != nil {
				return err
			}
			return a.emit(cmd, res, webhookDeliveriesTable(res.Deliveries), "No webhook deliveries found.")
		},
	}
	f := c.Flags()
	f.IntVar(&in.EndpointID, "endpoint-id", 0, "only deliveries for this endpoint")
	f.StringVar(&in.Status, "status", "", "filter by delivery status: PENDING|PROCESSING|DELIVERED|FAILED")
	f.IntVar(&in.Start, "start", 0, "pagination offset (default 0)")
	f.IntVar(&in.Limit, "limit", 0, "page size 1-200 (default 50)")
	return c
}

func (a *App) newWebhookDeliveryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delivery <id>",
		Short: "Show a single webhook delivery with its full payload",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := webhookIDArg(args[0])
			if err != nil {
				return err
			}
			d, err := a.client().Webhook.Delivery(cmd.Context(), id)
			if err != nil {
				return err
			}
			return a.emit(cmd, d, webhookDeliveryTable(d), "")
		},
	}
}

func (a *App) newWebhookEventTypesCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "event-types",
		Aliases: []string{"events"},
		Short:   "List the event types a webhook endpoint can subscribe to",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			types, err := a.client().Webhook.EventTypes(cmd.Context())
			if err != nil {
				return err
			}
			tbl := &Table{Columns: []string{"EVENT TYPE"}}
			for _, typ := range types {
				tbl.AddRow(typ)
			}
			return a.emit(cmd, types, tbl, "No event types found.")
		},
	}
}
