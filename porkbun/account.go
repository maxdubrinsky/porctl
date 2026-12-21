package porkbun

import (
	"context"
	"fmt"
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
