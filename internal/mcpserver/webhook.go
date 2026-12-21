package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type webhookIDInput struct {
	ID int `json:"id" jsonschema:"the numeric webhook endpoint id"`
}

type webhookDeliveryIDInput struct {
	ID int `json:"id" jsonschema:"the numeric webhook delivery id"`
}

type webhookDeliveriesInput struct {
	EndpointID int    `json:"endpointId,omitempty" jsonschema:"optional: only deliveries for this endpoint id"`
	Status     string `json:"status,omitempty" jsonschema:"optional delivery status filter: PENDING, PROCESSING, DELIVERED, or FAILED"`
	Start      int    `json:"start,omitempty" jsonschema:"optional pagination offset (default 0)"`
	Limit      int    `json:"limit,omitempty" jsonschema:"optional page size 1-200 (default 50)"`
}

type webhookListOutput struct {
	Endpoints []porkbun.WebhookEndpoint `json:"endpoints"`
}

type webhookEventTypesOutput struct {
	EventTypes []string `json:"eventTypes"`
}

func registerWebhookTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_webhook_list",
		Description: "List webhook endpoints on the account with their URL, event subscriptions, status, and delivery health.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *webhookListOutput, error) {
		endpoints, err := c.Webhook.List(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &webhookListOutput{Endpoints: endpoints}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_webhook_get",
		Description: "Get a webhook endpoint by id, including delivery health. The signing secret is included only for keys permitted to see it.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in webhookIDInput) (*mcp.CallToolResult, *porkbun.WebhookEndpoint, error) {
		ep, err := c.Webhook.Get(ctx, in.ID)
		return nil, ep, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_webhook_deliveries",
		Description: "List recent webhook delivery attempts across the account (newest first), optionally filtered by endpoint or status.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in webhookDeliveriesInput) (*mcp.CallToolResult, *porkbun.WebhookDeliveries, error) {
		res, err := c.Webhook.Deliveries(ctx, porkbun.WebhookDeliveriesInput{
			EndpointID: in.EndpointID,
			Status:     in.Status,
			Start:      in.Start,
			Limit:      in.Limit,
		})
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_webhook_delivery",
		Description: "Fetch a single webhook delivery by id, including the full event payload that was (or will be) sent.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in webhookDeliveryIDInput) (*mcp.CallToolResult, *porkbun.WebhookDelivery, error) {
		d, err := c.Webhook.Delivery(ctx, in.ID)
		return nil, d, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_webhook_event_types",
		Description: "List the event types a webhook endpoint can subscribe to.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *webhookEventTypesOutput, error) {
		types, err := c.Webhook.EventTypes(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &webhookEventTypesOutput{EventTypes: types}, nil
	})
}
