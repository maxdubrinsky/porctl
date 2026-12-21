package porkbun

import (
	"context"
	"fmt"
)

type EmailService struct {
	client *Client
}

func newEmailService(c *Client) *EmailService {
	return &EmailService{client: c}
}

type EmailForward struct {
	Address   string `json:"address"`
	ForwardTo string `json:"forwardTo"`
	Created   string `json:"created,omitempty"`
}

type EmailForwardLimits struct {
	Used int `json:"used"`
	Max  int `json:"max"`
}

type EmailMXRecord struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Prio    string `json:"prio"`
}

type EmailDNSChanges struct {
	MXRecordsRemoved []EmailMXRecord `json:"mxRecordsRemoved,omitempty"`
	SPF              string          `json:"spf,omitempty"`
	SPFBefore        string          `json:"spfBefore,omitempty"`
	SPFAfter         string          `json:"spfAfter,omitempty"`
}

type EmailForwards struct {
	apiStatus
	Domain        string              `json:"domain,omitempty"`
	Forwards      []EmailForward      `json:"forwards"`
	Limits        *EmailForwardLimits `json:"limits,omitempty"`
	DNSConfigured bool                `json:"dnsConfigured"`
}

type EmailForwardInput struct {
	Address           string
	ForwardTo         string
	ConfirmDNSChanges bool
	DryRun            bool
}

type EmailForwardResult struct {
	apiStatus
	Domain     string              `json:"domain,omitempty"`
	Address    string              `json:"address,omitempty"`
	ForwardTo  string              `json:"forwardTo,omitempty"`
	DNSChanges *EmailDNSChanges    `json:"dnsChanges,omitempty"`
	Limits     *EmailForwardLimits `json:"limits,omitempty"`
}

type EmailDeleteForwardResult struct {
	apiStatus
	Address           string `json:"address,omitempty"`
	ForwardTo         string `json:"forwardTo,omitempty"`
	DNSRecordsRemoved bool   `json:"dnsRecordsRemoved"`
}

type EmailMailbox struct {
	ID           int     `json:"id"`
	Address      *string `json:"address"`
	Status       string  `json:"status"`
	Trial        bool    `json:"trial"`
	Expires      string  `json:"expires,omitempty"`
	Quota        string  `json:"quota,omitempty"`
	AutoRenews   bool    `json:"autoRenews"`
	RenewalPrice int     `json:"renewalPrice,omitempty"`
}

type EmailMailboxPrice struct {
	Amount    int    `json:"amount"`
	Formatted string `json:"formatted"`
	Interval  string `json:"interval"`
}

type EmailMailboxes struct {
	apiStatus
	Mailboxes      []EmailMailbox     `json:"mailboxes"`
	Price          *EmailMailboxPrice `json:"price,omitempty"`
	ClientSettings map[string]any     `json:"clientSettings,omitempty"`
}

type EmailSetupMailboxInput struct {
	Address           string
	Password          string
	ConfirmDNSChanges bool
	DryRun            bool
	MailboxID         int
}

type EmailCreateMailboxInput struct {
	Address           string
	Password          string
	ConfirmDNSChanges bool
	DryRun            bool
	Cost              int
	AgreeToTerms      bool
	PayWith           string
	CardPaymentID     string
	USDCCheckoutID    string
}

type EmailRenewMailboxInput struct {
	MailboxID      int
	Address        string
	Cost           int
	AgreeToTerms   bool
	PayWith        string
	CardPaymentID  string
	USDCCheckoutID string
	DryRun         bool
}

type EmailMailboxResult struct {
	apiStatus
	Domain            string           `json:"domain,omitempty"`
	Mailbox           *EmailMailbox    `json:"mailbox,omitempty"`
	Password          string           `json:"password,omitempty"`
	PasswordGenerated bool             `json:"passwordGenerated,omitempty"`
	DNSChanges        *EmailDNSChanges `json:"dnsChanges,omitempty"`
	ClientSettings    map[string]any   `json:"clientSettings,omitempty"`
	OrderID           int              `json:"orderId,omitempty"`
	Charged           int              `json:"charged,omitempty"`
	SetupComplete     *bool            `json:"setupComplete,omitempty"`
	MailboxID         int              `json:"mailboxId,omitempty"`
}

type EmailRenewMailboxResult struct {
	apiStatus
	Mailbox      *EmailMailbox `json:"mailbox,omitempty"`
	OrderID      int           `json:"orderId,omitempty"`
	Charged      int           `json:"charged,omitempty"`
	ExpiresAfter string        `json:"expiresAfter,omitempty"`
}

func (s *EmailService) GetForwards(ctx context.Context, domain string) (*EmailForwards, error) {
	var r EmailForwards
	if err := s.client.do(ctx, "/email/getForwards/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *EmailService) AddForward(ctx context.Context, domain string, in EmailForwardInput) (*EmailForwardResult, error) {
	body := map[string]any{
		"address":   in.Address,
		"forwardTo": in.ForwardTo,
	}
	if in.ConfirmDNSChanges {
		body["confirmDnsChanges"] = true
	}
	if in.DryRun {
		body["dryRun"] = true
	}
	var r EmailForwardResult
	if err := s.client.do(ctx, "/email/addForward/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *EmailService) DeleteForward(ctx context.Context, domain, address, forwardTo string) (*EmailDeleteForwardResult, error) {
	body := map[string]any{
		"address":   address,
		"forwardTo": forwardTo,
	}
	var r EmailDeleteForwardResult
	if err := s.client.do(ctx, "/email/deleteForward/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *EmailService) GetMailboxes(ctx context.Context, domain string) (*EmailMailboxes, error) {
	var r EmailMailboxes
	if err := s.client.do(ctx, "/email/getMailboxes/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *EmailService) SetupMailbox(ctx context.Context, domain string, in EmailSetupMailboxInput) (*EmailMailboxResult, error) {
	body := map[string]any{"address": in.Address}
	if in.Password != "" {
		body["password"] = in.Password
	}
	if in.ConfirmDNSChanges {
		body["confirmDnsChanges"] = true
	}
	if in.DryRun {
		body["dryRun"] = true
	}
	if in.MailboxID > 0 {
		body["mailboxId"] = in.MailboxID
	}
	var r EmailMailboxResult
	if err := s.client.do(ctx, "/email/setupMailbox/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *EmailService) CreateMailbox(ctx context.Context, domain string, in EmailCreateMailboxInput) (*EmailMailboxResult, error) {
	if !in.AgreeToTerms {
		return nil, fmt.Errorf("porkbun: agreeToTerms must be accepted to create a mailbox")
	}
	body := map[string]any{
		"address":      in.Address,
		"cost":         in.Cost,
		"agreeToTerms": "yes",
	}
	if in.Password != "" {
		body["password"] = in.Password
	}
	if in.ConfirmDNSChanges {
		body["confirmDnsChanges"] = true
	}
	if in.DryRun {
		body["dryRun"] = true
	}
	if in.PayWith != "" {
		body["payWith"] = in.PayWith
	}
	if in.CardPaymentID != "" {
		body["cardPaymentId"] = in.CardPaymentID
	}
	if in.USDCCheckoutID != "" {
		body["usdcCheckoutId"] = in.USDCCheckoutID
	}
	var r EmailMailboxResult
	if err := s.client.do(ctx, "/email/createMailbox/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *EmailService) RenewMailbox(ctx context.Context, domain string, in EmailRenewMailboxInput) (*EmailRenewMailboxResult, error) {
	if !in.AgreeToTerms {
		return nil, fmt.Errorf("porkbun: agreeToTerms must be accepted to renew a mailbox")
	}
	body := map[string]any{"cost": in.Cost, "agreeToTerms": "yes"}
	if in.MailboxID > 0 {
		body["mailboxId"] = in.MailboxID
	}
	if in.Address != "" {
		body["address"] = in.Address
	}
	if in.PayWith != "" {
		body["payWith"] = in.PayWith
	}
	if in.CardPaymentID != "" {
		body["cardPaymentId"] = in.CardPaymentID
	}
	if in.USDCCheckoutID != "" {
		body["usdcCheckoutId"] = in.USDCCheckoutID
	}
	if in.DryRun {
		body["dryRun"] = true
	}
	var r EmailRenewMailboxResult
	if err := s.client.do(ctx, "/email/renewMailbox/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
