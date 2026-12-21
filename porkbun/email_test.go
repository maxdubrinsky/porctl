package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func emailTestBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("body not JSON object: %v", err)
	}
	return m
}

func TestEmailGetForwards(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/email/getForwards/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","forwards":[
			{"address":"info@example.com","forwardTo":"me@example.net","created":"2026-10-07 17:46:11"},
			{"address":"sales@example.com","forwardTo":"me@example.net","created":"2026-10-08 09:00:00"}
		],"limits":{"used":2,"max":20},"dnsConfigured":true}`)
	})

	res, err := c.Email.GetForwards(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || len(res.Forwards) != 2 {
		t.Fatalf("result = %+v", res)
	}
	if res.Forwards[0].Address != "info@example.com" || res.Forwards[0].ForwardTo != "me@example.net" || res.Forwards[0].Created != "2026-10-07 17:46:11" {
		t.Errorf("forwards[0] = %+v", res.Forwards[0])
	}
	if res.Limits == nil || res.Limits.Used != 2 || res.Limits.Max != 20 {
		t.Errorf("limits = %+v", res.Limits)
	}
	if !res.DNSConfigured {
		t.Errorf("dnsConfigured = false, want true")
	}
}

func TestEmailAddForward(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/email/addForward/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		bodies = append(bodies, emailTestBody(t, r))
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","address":"info@example.com","forwardTo":"me@example.net","dnsChanges":{"mxRecordsRemoved":[{"id":"123","content":"mx.other.net","prio":"10"}],"spf":"merge","spfBefore":"v=spf1 include:x ~all","spfAfter":"v=spf1 include:x include:_spf.porkbun.com ~all"},"limits":{"used":3,"max":20}}`)
	})

	res, err := c.Email.AddForward(context.Background(), "example.com", EmailForwardInput{
		Address:           "info",
		ForwardTo:         "me@example.net",
		ConfirmDNSChanges: true,
		DryRun:            true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 {
		t.Fatalf("requests = %d, want 1", len(bodies))
	}
	b := bodies[0]
	if b["address"] != "info" || b["forwardTo"] != "me@example.net" {
		t.Errorf("body = %v", b)
	}
	if b["confirmDnsChanges"] != true || b["dryRun"] != true {
		t.Errorf("optional flags not sent: %v", b)
	}
	if res.Domain != "example.com" || res.Address != "info@example.com" || res.ForwardTo != "me@example.net" {
		t.Errorf("result = %+v", res)
	}
	if res.DNSChanges == nil || res.DNSChanges.SPF != "merge" || len(res.DNSChanges.MXRecordsRemoved) != 1 {
		t.Fatalf("dnsChanges = %+v", res.DNSChanges)
	}
	if rec := res.DNSChanges.MXRecordsRemoved[0]; rec.ID != "123" || rec.Content != "mx.other.net" || rec.Prio != "10" {
		t.Errorf("mx record = %+v", rec)
	}
	if res.DNSChanges.SPFBefore != "v=spf1 include:x ~all" || res.DNSChanges.SPFAfter == "" {
		t.Errorf("spf fields = %+v", res.DNSChanges)
	}
	if res.Limits == nil || res.Limits.Used != 3 || res.Limits.Max != 20 {
		t.Errorf("limits = %+v", res.Limits)
	}

	if _, err := c.Email.AddForward(context.Background(), "example.com", EmailForwardInput{
		Address:   "x",
		ForwardTo: "y@example.net",
	}); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 2 {
		t.Fatalf("requests = %d, want 2", len(bodies))
	}
	if _, ok := bodies[1]["confirmDnsChanges"]; ok {
		t.Errorf("confirmDnsChanges should be omitted: %v", bodies[1])
	}
	if _, ok := bodies[1]["dryRun"]; ok {
		t.Errorf("dryRun should be omitted: %v", bodies[1])
	}
}

func TestEmailDeleteForward(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/email/deleteForward/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = emailTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","address":"info@example.com","forwardTo":"me@example.net","dnsRecordsRemoved":true}`)
	})

	res, err := c.Email.DeleteForward(context.Background(), "example.com", "info", "me@example.net")
	if err != nil {
		t.Fatal(err)
	}
	if got["address"] != "info" || got["forwardTo"] != "me@example.net" {
		t.Errorf("body = %v", got)
	}
	if res.Address != "info@example.com" || res.ForwardTo != "me@example.net" || !res.DNSRecordsRemoved {
		t.Errorf("result = %+v", res)
	}
}

func TestEmailGetMailboxes(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/email/getMailboxes/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","mailboxes":[
			{"id":8095474,"address":"me@example.com","status":"ACTIVE","trial":false,"expires":"2027-10-08 12:00:00","quota":"10G","autoRenews":true,"renewalPrice":3600},
			{"id":8095475,"address":null,"status":"PENDINGSETUP","trial":true,"quota":"10G","autoRenews":false,"renewalPrice":0}
		],"price":{"amount":3600,"formatted":"$36.00","interval":"year"},"clientSettings":{"imap":"imap.porkbun.com:993","smtp":"smtp.porkbun.com:587"}}`)
	})

	res, err := c.Email.GetMailboxes(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Mailboxes) != 2 {
		t.Fatalf("mailboxes = %+v", res.Mailboxes)
	}
	m := res.Mailboxes[0]
	if m.ID != 8095474 || m.Address == nil || *m.Address != "me@example.com" || m.Status != "ACTIVE" || m.Trial || !m.AutoRenews || m.RenewalPrice != 3600 || m.Quota != "10G" {
		t.Errorf("mailbox[0] = %+v", m)
	}
	if m.Expires != "2027-10-08 12:00:00" {
		t.Errorf("expires = %q", m.Expires)
	}
	pending := res.Mailboxes[1]
	if pending.Address != nil || pending.Status != "PENDINGSETUP" || !pending.Trial || pending.AutoRenews {
		t.Errorf("pending mailbox = %+v", pending)
	}
	if res.Price == nil || res.Price.Amount != 3600 || res.Price.Formatted != "$36.00" || res.Price.Interval != "year" {
		t.Errorf("price = %+v", res.Price)
	}
	if len(res.ClientSettings) != 2 || res.ClientSettings["imap"] != "imap.porkbun.com:993" {
		t.Errorf("clientSettings = %+v", res.ClientSettings)
	}
}

func TestEmailSetupMailbox(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/email/setupMailbox/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = emailTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","mailbox":{"id":8095474,"address":"me@example.com","status":"ACTIVE","trial":false,"expires":"2027-10-08 12:00:00","quota":"10G","autoRenews":true,"renewalPrice":3600},"password":"generated-pw","passwordGenerated":true,"dnsChanges":{"mxRecordsRemoved":[{"id":"10","content":"mx.other.net","prio":"10"}],"spf":"merge"},"clientSettings":{"imap":"imap.porkbun.com:993"},"message":"Mailbox ready"}`)
	})

	res, err := c.Email.SetupMailbox(context.Background(), "example.com", EmailSetupMailboxInput{
		Address:           "me",
		Password:          "pw",
		ConfirmDNSChanges: true,
		DryRun:            true,
		MailboxID:         8095474,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["address"] != "me" || got["password"] != "pw" || got["confirmDnsChanges"] != true || got["dryRun"] != true || got["mailboxId"] != float64(8095474) {
		t.Errorf("body = %v", got)
	}
	if res.Domain != "example.com" || res.Mailbox == nil || res.Mailbox.ID != 8095474 || res.Mailbox.Address == nil || *res.Mailbox.Address != "me@example.com" {
		t.Errorf("result mailbox = %+v", res.Mailbox)
	}
	if res.Password != "generated-pw" || !res.PasswordGenerated {
		t.Errorf("password = %q generated=%v", res.Password, res.PasswordGenerated)
	}
	if res.DNSChanges == nil || res.DNSChanges.SPF != "merge" || len(res.DNSChanges.MXRecordsRemoved) != 1 {
		t.Errorf("dnsChanges = %+v", res.DNSChanges)
	}
	if len(res.ClientSettings) != 1 || res.ClientSettings["imap"] != "imap.porkbun.com:993" {
		t.Errorf("clientSettings = %+v", res.ClientSettings)
	}
	if res.Message != "Mailbox ready" {
		t.Errorf("message = %q", res.Message)
	}
}

func TestEmailCreateMailbox(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/email/createMailbox/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = emailTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","mailbox":{"id":8095474,"address":"me@example.com","status":"ACTIVE"},"password":"gen","passwordGenerated":true,"dnsChanges":{"spf":"set"},"clientSettings":{"webmail":"https://webmail.porkbun.email"},"orderId":777,"charged":3600,"message":"Mailbox created","setupComplete":false,"mailboxId":8095474}`)
	})

	res, err := c.Email.CreateMailbox(context.Background(), "example.com", EmailCreateMailboxInput{
		Address:           "me",
		Password:          "pw",
		ConfirmDNSChanges: true,
		DryRun:            true,
		Cost:              3600,
		AgreeToTerms:      true,
		PayWith:           "card",
		CardPaymentID:     "cp_1",
		USDCCheckoutID:    "uc_1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["address"] != "me" || got["cost"] != float64(3600) || got["agreeToTerms"] != "yes" {
		t.Errorf("body = %v", got)
	}
	if got["password"] != "pw" || got["confirmDnsChanges"] != true || got["dryRun"] != true {
		t.Errorf("body optional flags = %v", got)
	}
	if got["payWith"] != "card" || got["cardPaymentId"] != "cp_1" || got["usdcCheckoutId"] != "uc_1" {
		t.Errorf("body payment fields = %v", got)
	}
	if res.Domain != "example.com" || res.Mailbox == nil || res.Mailbox.ID != 8095474 {
		t.Errorf("result = %+v", res)
	}
	if res.Password != "gen" || !res.PasswordGenerated {
		t.Errorf("password = %q generated=%v", res.Password, res.PasswordGenerated)
	}
	if res.OrderID != 777 || res.Charged != 3600 || res.Message != "Mailbox created" {
		t.Errorf("order/charge/message = %d %d %q", res.OrderID, res.Charged, res.Message)
	}
	if res.SetupComplete == nil || *res.SetupComplete {
		t.Errorf("setupComplete = %v, want false", res.SetupComplete)
	}
	if res.MailboxID != 8095474 {
		t.Errorf("mailboxId = %d", res.MailboxID)
	}
	if res.DNSChanges == nil || res.DNSChanges.SPF != "set" {
		t.Errorf("dnsChanges = %+v", res.DNSChanges)
	}
	if len(res.ClientSettings) != 1 {
		t.Errorf("clientSettings = %+v", res.ClientSettings)
	}
}

func TestEmailRenewMailbox(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/email/renewMailbox/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = emailTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","mailbox":{"id":8095474,"address":"me@example.com","status":"ACTIVE","expires":"2028-10-08 12:00:00"},"orderId":555,"charged":3600,"expiresAfter":"2028-10-08 12:00:00","message":"Renewed"}`)
	})

	res, err := c.Email.RenewMailbox(context.Background(), "example.com", EmailRenewMailboxInput{
		MailboxID:      8095474,
		Address:        "me",
		Cost:           3600,
		AgreeToTerms:   true,
		PayWith:        "usdc",
		CardPaymentID:  "cp_2",
		USDCCheckoutID: "uc_9",
		DryRun:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["mailboxId"] != float64(8095474) || got["address"] != "me" || got["cost"] != float64(3600) || got["agreeToTerms"] != "yes" {
		t.Errorf("body = %v", got)
	}
	if got["payWith"] != "usdc" || got["cardPaymentId"] != "cp_2" || got["usdcCheckoutId"] != "uc_9" || got["dryRun"] != true {
		t.Errorf("body optional fields = %v", got)
	}
	if res.Mailbox == nil || res.Mailbox.ID != 8095474 || res.Mailbox.Expires != "2028-10-08 12:00:00" {
		t.Errorf("mailbox = %+v", res.Mailbox)
	}
	if res.OrderID != 555 || res.Charged != 3600 || res.ExpiresAfter != "2028-10-08 12:00:00" || res.Message != "Renewed" {
		t.Errorf("result = %+v", res)
	}
}
