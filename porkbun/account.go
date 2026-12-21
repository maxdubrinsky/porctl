package porkbun

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// AccountBalance is the response from [Client.Balance]. It reports the
// account's available API credit. All monetary amounts are in US cents.
type AccountBalance struct {
	apiStatus
	// Balance is the available account credit, in cents.
	Balance int `json:"balance"`
	// Display is the API-provided human-readable balance (e.g. "$12.34"). It
	// may be empty; prefer Dollars for a value derived from Balance.
	Display string `json:"display,omitempty"`
}

// IsZero reports whether the account holds no spendable credit. A zero balance
// is the safe state for a key-holding agent: with auto-topup also disabled the
// API cannot spend anything, because it can neither add funds nor transfer
// domains out of the account.
func (b *AccountBalance) IsZero() bool { return b == nil || b.Balance == 0 }

// Dollars formats the balance as a dollar string (e.g. "$12.34").
func (b *AccountBalance) Dollars() string {
	if b == nil {
		return centsToDollars(0)
	}
	return centsToDollars(b.Balance)
}

// APISettings is the response from [Client.APISettings]. It exposes the
// account's API spend-control guards and the current calendar month's spend.
// All monetary amounts are in US cents. Nullable cents fields are *int so a
// disabled guard (null) is distinguishable from a zero amount: for example,
// MonthlySpendLimit == nil means "no limit", not "no spend allowed".
type APISettings struct {
	apiStatus
	// Settings holds the configured spend-control guards.
	Settings APISpendSettings `json:"settings"`
	// MonthlySpend is the total API spend in the current calendar month, in
	// cents.
	MonthlySpend int            `json:"monthlySpend"`
	SpendLimit   *APISpendLimit `json:"spendLimit,omitempty"`
}

type APISpendLimit struct {
	Limit     *int   `json:"limit"`
	Source    string `json:"source"`
	Spent     int    `json:"spent"`
	Remaining *int   `json:"remaining"`
}

// APISpendSettings holds the account's API spend-control guards. All amounts
// are in cents; nil pointers mean the corresponding guard is disabled.
type APISpendSettings struct {
	// MonthlySpendLimit caps API spend per calendar month, in cents. nil means
	// no limit is configured.
	MonthlySpendLimit *int `json:"monthlySpendLimit"`
	// LowBalanceAlert triggers an alert email when the balance drops below this
	// amount, in cents. nil means the alert is disabled.
	LowBalanceAlert *int `json:"lowBalanceAlert"`
	// AutoTopup reports whether automatic balance top-up is enabled. When true,
	// the account can refill its own credit, so a key-holding agent's spending
	// is no longer bounded by the current balance.
	AutoTopup bool `json:"autoTopup"`
	// TopupThreshold triggers an auto top-up when the balance falls below this
	// amount, in cents. nil means disabled.
	TopupThreshold *int `json:"topupThreshold"`
	// TopupAmount is the amount added during an auto top-up, in cents. nil means
	// unset.
	TopupAmount *int `json:"topupAmount"`
}

// Balance returns the account's available API credit. It requires credentials.
func (c *Client) Balance(ctx context.Context) (*AccountBalance, error) {
	var r AccountBalance
	if err := c.do(ctx, "/account/balance", nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// APISettings returns the account's API spend-control settings and the current
// month's spend. It requires credentials.
func (c *Client) APISettings(ctx context.Context) (*APISettings, error) {
	var r APISettings
	if err := c.do(ctx, "/account/apiSettings", nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// centsToDollars formats an integer number of cents as a dollar string
// (e.g. 1234 -> "$12.34", -500 -> "-$5.00").
func centsToDollars(cents int) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s$%d.%02d", sign, cents/100, cents%100)
}

type AutoTopupConfig struct {
	apiStatus
	Enabled             bool        `json:"enabled"`
	Threshold           *int        `json:"threshold"`
	Amount              *int        `json:"amount"`
	EffectiveAmount     int         `json:"effectiveAmount"`
	DefaultAmount       int         `json:"defaultAmount"`
	PaymentMethodOnFile bool        `json:"paymentMethodOnFile"`
	Cards               []SavedCard `json:"cards,omitempty"`
	Balance             int         `json:"balance"`
	ChargesToday        int         `json:"chargesToday"`
	ChargesThisMonth    int         `json:"chargesThisMonth"`
	MaxChargesPerDay    int         `json:"maxChargesPerDay"`
	MaxChargesPerMonth  int         `json:"maxChargesPerMonth"`
}

type SavedCard struct {
	Role            string `json:"role"`
	Type            string `json:"type"`
	Brand           string `json:"brand"`
	Last4           string `json:"last4,omitempty"`
	ExpMonth        *int   `json:"expMonth,omitempty"`
	ExpYear         *int   `json:"expYear,omitempty"`
	Nickname        string `json:"nickname,omitempty"`
	Status          string `json:"status"`
	LastDeclineCode string `json:"lastDeclineCode,omitempty"`
	RetryAfter      string `json:"retryAfter,omitempty"`
	UsedForTopups   bool   `json:"usedForTopups"`
}

type AutoTopupRequest struct {
	Enabled   *bool
	Threshold *int
	Amount    *int
	DryRun    bool
}

func (c *Client) AutoTopup(ctx context.Context) (*AutoTopupConfig, error) {
	var r AutoTopupConfig
	if err := c.doGet(ctx, "/account/autoTopup", nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *Client) SetAutoTopup(ctx context.Context, req AutoTopupRequest) (*AutoTopupConfig, error) {
	body := map[string]any{}
	if req.Enabled != nil {
		body["enabled"] = *req.Enabled
	} else {
		cur, err := c.AutoTopup(ctx)
		if err != nil {
			return nil, err
		}
		body["enabled"] = cur.Enabled
	}
	if req.Threshold != nil {
		body["threshold"] = *req.Threshold
	}
	if req.Amount != nil {
		body["amount"] = *req.Amount
	}
	if req.DryRun {
		body["dryRun"] = true
	}
	var r AutoTopupConfig
	if err := c.do(ctx, "/account/autoTopup", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type InvoiceListOptions struct {
	Year  int
	Start int
	Limit int
}

type InvoiceSummary struct {
	ID         int      `json:"id"`
	Date       string   `json:"date"`
	State      string   `json:"state"`
	TotalCents int      `json:"total_cents"`
	Total      string   `json:"total"`
	ItemCount  int      `json:"itemCount"`
	Domains    []string `json:"domains,omitempty"`
	URL        string   `json:"url,omitempty"`
}

type InvoiceList struct {
	apiStatus
	Invoices []InvoiceSummary `json:"invoices"`
	Total    int              `json:"total"`
	Start    int              `json:"start"`
	Limit    int              `json:"limit"`
	Years    []int            `json:"years,omitempty"`
}

func (c *Client) Invoices(ctx context.Context, opts *InvoiceListOptions) (*InvoiceList, error) {
	q := url.Values{}
	if opts != nil {
		if opts.Year > 0 {
			q.Set("year", strconv.Itoa(opts.Year))
		}
		if opts.Start > 0 {
			q.Set("start", strconv.Itoa(opts.Start))
		}
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
	}
	var r InvoiceList
	if err := c.doGet(ctx, "/account/invoices", q, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type InvoiceBillTo struct {
	Company string `json:"company,omitempty"`
	Name    string `json:"name,omitempty"`
	Address string `json:"address,omitempty"`
	VAT     string `json:"vat,omitempty"`
}

type InvoiceItem struct {
	Domain        string   `json:"domain"`
	Product       string   `json:"product"`
	Type          string   `json:"type"`
	Years         *int     `json:"years,omitempty"`
	Expires       string   `json:"expires,omitempty"`
	Status        string   `json:"status"`
	PriceCents    int      `json:"price_cents"`
	DiscountCents int      `json:"discount_cents"`
	Tags          []string `json:"tags,omitempty"`
}

type InvoiceDetail struct {
	ID              int           `json:"id"`
	Date            string        `json:"date"`
	State           string        `json:"state"`
	BillTo          InvoiceBillTo `json:"billTo"`
	PaymentMethods  []string      `json:"paymentMethods,omitempty"`
	Items           []InvoiceItem `json:"items"`
	GrossCents      int           `json:"gross_cents"`
	RefundedCents   int           `json:"refunded_cents"`
	TotalCents      int           `json:"total_cents"`
	Total           string        `json:"total"`
	Currency        string        `json:"currency"`
	URL             string        `json:"url,omitempty"`
	PDFURL          string        `json:"pdfUrl,omitempty"`
	DownloadURL     string        `json:"downloadUrl,omitempty"`
	DownloadExpires string        `json:"downloadExpires,omitempty"`
}

func (c *Client) Invoice(ctx context.Context, orderID int) (*InvoiceDetail, error) {
	var r struct {
		apiStatus
		Invoice InvoiceDetail `json:"invoice"`
	}
	if err := c.doGet(ctx, "/account/invoice/"+seg(strconv.Itoa(orderID)), nil, &r); err != nil {
		return nil, err
	}
	return &r.Invoice, nil
}

type InvoicePDF struct {
	apiStatus
	Filename        string `json:"filename"`
	ContentType     string `json:"contentType"`
	SizeBytes       int    `json:"sizeBytes"`
	ContentBase64   string `json:"contentBase64"`
	DownloadURL     string `json:"downloadUrl,omitempty"`
	DownloadExpires string `json:"downloadExpires,omitempty"`
}

func (c *Client) InvoicePDF(ctx context.Context, orderID int) (*InvoicePDF, error) {
	var r InvoicePDF
	if err := c.doGet(ctx, "/account/invoicePdf/"+seg(strconv.Itoa(orderID)), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type TopupOptions struct {
	Amount *int
	DryRun bool
}

type ChargedCard struct {
	Type       string `json:"type"`
	Brand      string `json:"brand"`
	Last4      string `json:"last4,omitempty"`
	ExpMonth   *int   `json:"expMonth,omitempty"`
	ExpYear    *int   `json:"expYear,omitempty"`
	Nickname   string `json:"nickname,omitempty"`
	UsedBackup bool   `json:"usedBackup,omitempty"`
}

type DeclinedCard struct {
	Type        string `json:"type"`
	Brand       string `json:"brand"`
	Last4       string `json:"last4,omitempty"`
	ExpMonth    *int   `json:"expMonth,omitempty"`
	ExpYear     *int   `json:"expYear,omitempty"`
	Nickname    string `json:"nickname,omitempty"`
	DeclineCode string `json:"declineCode"`
}

type TopupResult struct {
	apiStatus
	Charged           int            `json:"charged"`
	ChargedDisplay    string         `json:"chargedDisplay,omitempty"`
	Balance           int            `json:"balance"`
	BalanceDisplay    string         `json:"balanceDisplay,omitempty"`
	OrderID           int            `json:"orderId"`
	UsedDefaultAmount bool           `json:"usedDefaultAmount"`
	ChargesToday      int            `json:"chargesToday"`
	ChargesThisMonth  int            `json:"chargesThisMonth"`
	Simulated         bool           `json:"simulated"`
	Card              *ChargedCard   `json:"card,omitempty"`
	UsedBackup        bool           `json:"usedBackup"`
	DeclinedFirst     []DeclinedCard `json:"declinedFirst,omitempty"`
}

func (c *Client) Topup(ctx context.Context, opts TopupOptions) (*TopupResult, error) {
	body := map[string]any{}
	if opts.Amount != nil {
		body["amount"] = *opts.Amount
	}
	if opts.DryRun {
		body["dryRun"] = true
	}
	var r TopupResult
	if err := c.do(ctx, "/account/topup", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type CryptoTopupResult struct {
	apiStatus
	CheckoutID           string `json:"checkoutId"`
	AmountCents          int    `json:"amount_cents"`
	EstimatedFeeCents    int    `json:"estimatedFee_cents"`
	EstimatedCreditCents int    `json:"estimatedCredit_cents"`
	Currency             string `json:"currency"`
	Network              string `json:"network"`
	PayURL               string `json:"payUrl"`
	X402URL              string `json:"x402Url,omitempty"`
	ExpiresAt            string `json:"expiresAt,omitempty"`
}

func (c *Client) TopupCrypto(ctx context.Context, amount int, dryRun bool) (*CryptoTopupResult, error) {
	body := map[string]any{"amount": amount}
	if dryRun {
		body["dryRun"] = true
	}
	var r CryptoTopupResult
	if err := c.do(ctx, "/account/topupCrypto", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type CryptoTopupStatus struct {
	apiStatus
	CheckoutID   string `json:"checkoutId"`
	State        string `json:"state"`
	Credited     bool   `json:"credited"`
	BalanceCents int    `json:"balance_cents"`
	Balance      string `json:"balance"`
}

func (c *Client) TopupCryptoStatus(ctx context.Context, checkoutID string) (*CryptoTopupStatus, error) {
	var r CryptoTopupStatus
	if err := c.doGet(ctx, "/account/topupCryptoStatus/"+seg(checkoutID), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type MppTopupResult struct {
	apiStatus
	AmountCents int      `json:"amount_cents"`
	PayURL      string   `json:"payUrl"`
	ExpiresAt   string   `json:"expiresAt"`
	Protocol    string   `json:"protocol"`
	Methods     []string `json:"methods,omitempty"`
}

func (c *Client) TopupMpp(ctx context.Context, amount int, dryRun bool) (*MppTopupResult, error) {
	body := map[string]any{"amount": amount}
	if dryRun {
		body["dryRun"] = true
	}
	var r MppTopupResult
	if err := c.do(ctx, "/account/topupMpp", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type VerifyEmailSendResult struct {
	apiStatus
	Sent              bool   `json:"sent"`
	CodeAlreadySent   bool   `json:"codeAlreadySent"`
	AlreadyVerified   bool   `json:"alreadyVerified"`
	SentTo            string `json:"sentTo,omitempty"`
	ExpiresInMinutes  int    `json:"expiresInMinutes"`
	RetryAfterSeconds int    `json:"retryAfterSeconds"`
	PhoneVerified     bool   `json:"phoneVerified"`
}

func (c *Client) VerifyEmailSend(ctx context.Context) (*VerifyEmailSendResult, error) {
	var r VerifyEmailSendResult
	if err := c.do(ctx, "/account/verifyEmail/send", nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type VerifyEmailConfirmResult struct {
	apiStatus
	Verified        bool `json:"verified"`
	AlreadyVerified bool `json:"alreadyVerified"`
	PhoneVerified   bool `json:"phoneVerified"`
}

func (c *Client) VerifyEmailConfirm(ctx context.Context, code string) (*VerifyEmailConfirmResult, error) {
	var r VerifyEmailConfirmResult
	if err := c.do(ctx, "/account/verifyEmail/confirm", map[string]any{"code": code}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type VerifyPhoneSendResult struct {
	apiStatus
	Sent              bool   `json:"sent"`
	CodeAlreadySent   bool   `json:"codeAlreadySent"`
	AlreadyVerified   bool   `json:"alreadyVerified"`
	Channel           string `json:"channel"`
	SentTo            string `json:"sentTo,omitempty"`
	ExpiresInMinutes  int    `json:"expiresInMinutes"`
	RetryAfterSeconds int    `json:"retryAfterSeconds"`
}

func (c *Client) VerifyPhoneSend(ctx context.Context, channel string, dryRun bool) (*VerifyPhoneSendResult, error) {
	body := map[string]any{}
	if channel != "" {
		body["channel"] = channel
	}
	if dryRun {
		body["dryRun"] = true
	}
	var r VerifyPhoneSendResult
	if err := c.do(ctx, "/account/verifyPhone/send", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type VerifyPhoneConfirmResult struct {
	apiStatus
	Verified        bool `json:"verified"`
	AlreadyVerified bool `json:"alreadyVerified"`
	EmailVerified   bool `json:"emailVerified"`
}

func (c *Client) VerifyPhoneConfirm(ctx context.Context, code string) (*VerifyPhoneConfirmResult, error) {
	var r VerifyPhoneConfirmResult
	if err := c.do(ctx, "/account/verifyPhone/confirm", map[string]any{"code": code}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
