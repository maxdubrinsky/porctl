package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

type accountInvoiceListInput struct {
	Year  int `json:"year,omitempty" jsonschema:"optional year filter"`
	Start int `json:"start,omitempty" jsonschema:"optional pagination offset"`
	Limit int `json:"limit,omitempty" jsonschema:"optional maximum number of invoices (1-100)"`
}

type accountInvoiceInput struct {
	OrderID int `json:"orderId" jsonschema:"the numeric order ID of the invoice"`
}

type accountCryptoStatusInput struct {
	CheckoutID string `json:"checkoutId" jsonschema:"the checkout ID returned by the USDC top-up endpoint"`
}

type sandboxMockGetInput struct {
	Path  string `json:"path" jsonschema:"endpoint path after /mock, e.g. domain/listAll"`
	Error bool   `json:"error,omitempty" jsonschema:"return the error-response shape instead of success"`
}

type sandboxMockGetOutput struct {
	Mock map[string]any `json:"mock"`
}

func registerAccountExtrasTools(s *mcp.Server, c *porkbun.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "porkbun_account_autotopup",
		Description: "Get the account's auto top-up settings: whether auto top-up is enabled, the threshold, " +
			"configured and effective amounts, saved payment cards, and current charge counts.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *porkbun.AutoTopupConfig, error) {
		res, err := c.AutoTopup(ctx)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_account_invoices",
		Description: "List the account's invoices, newest first, optionally filtered by year and paginated.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in accountInvoiceListInput) (*mcp.CallToolResult, *porkbun.InvoiceList, error) {
		res, err := c.Invoices(ctx, &porkbun.InvoiceListOptions{Year: in.Year, Start: in.Start, Limit: in.Limit})
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_account_invoice",
		Description: "Get one invoice's details: bill-to information, payment methods, line items, and totals.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in accountInvoiceInput) (*mcp.CallToolResult, *porkbun.InvoiceDetail, error) {
		res, err := c.Invoice(ctx, in.OrderID)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_account_invoice_pdf",
		Description: "Get an invoice as a base64-encoded PDF, with filename and a temporary download URL.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in accountInvoiceInput) (*mcp.CallToolResult, *porkbun.InvoicePDF, error) {
		res, err := c.InvoicePDF(ctx, in.OrderID)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_account_topup_crypto_status",
		Description: "Get the status of a USDC (x402) top-up checkout: state, whether credit was added, and current balance.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in accountCryptoStatusInput) (*mcp.CallToolResult, *porkbun.CryptoTopupStatus, error) {
		res, err := c.TopupCryptoStatus(ctx, in.CheckoutID)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_sandbox_mock_list",
		Description: "List every endpoint that can be mocked by the credential-free mock server, with ready-to-call mock URLs.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, *porkbun.MockDirectory, error) {
		res, err := c.Sandbox.MockList(ctx)
		return nil, res, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "porkbun_sandbox_mock_get",
		Description: "Get a schema-accurate example response for any Porkbun endpoint from the credential-free mock server.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in sandboxMockGetInput) (*mcp.CallToolResult, *sandboxMockGetOutput, error) {
		status := ""
		if in.Error {
			status = "error"
		}
		res, err := c.Sandbox.MockGet(ctx, in.Path, status)
		if err != nil {
			return nil, nil, err
		}
		return nil, &sandboxMockGetOutput{Mock: res}, nil
	})
}
