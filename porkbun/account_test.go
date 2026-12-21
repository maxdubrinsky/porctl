package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestAutoTopupRead(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/account/autoTopup" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("X-API-Key") != "pk1_test" || r.Header.Get("X-Secret-API-Key") != "sk1_secret" {
			t.Errorf("auth headers = %v", r.Header)
		}
		io.WriteString(w, `{"status":"SUCCESS","enabled":true,"threshold":2000,"amount":null,
			"effectiveAmount":5000,"defaultAmount":5000,"paymentMethodOnFile":true,
			"cards":[{"role":"primary","type":"card","brand":"visa","last4":"4242","expMonth":1,"expYear":2030,"nickname":"work","status":"active","lastDeclineCode":null,"retryAfter":null,"usedForTopups":true}],
			"balance":1200,"chargesToday":1,"chargesThisMonth":3,"maxChargesPerDay":5,"maxChargesPerMonth":20,
			"warnings":["example warning"]}`)
	})

	cfg, err := c.AutoTopup(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Enabled || cfg.Threshold == nil || *cfg.Threshold != 2000 || cfg.Amount != nil {
		t.Errorf("config = %+v", cfg)
	}
	if cfg.EffectiveAmount != 5000 || cfg.DefaultAmount != 5000 || cfg.Balance != 1200 {
		t.Errorf("amounts = %+v", cfg)
	}
	if !cfg.PaymentMethodOnFile || !cfg.Cards[0].UsedForTopups || cfg.Cards[0].Role != "primary" {
		t.Errorf("card = %+v", cfg.Cards)
	}
	if cfg.Cards[0].Last4 != "4242" || cfg.Cards[0].ExpMonth == nil || *cfg.Cards[0].ExpMonth != 1 {
		t.Errorf("card details = %+v", cfg.Cards[0])
	}
	if cfg.ChargesToday != 1 || cfg.MaxChargesPerDay != 5 || cfg.ChargesThisMonth != 3 || cfg.MaxChargesPerMonth != 20 {
		t.Errorf("charges = %+v", cfg)
	}
	if len(cfg.Warnings) != 1 || cfg.Warnings[0] != "example warning" {
		t.Errorf("warnings = %v", cfg.Warnings)
	}
}

func TestSetAutoTopup(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/autoTopup" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["enabled"] != true || m["threshold"] != float64(2000) || m["amount"] != float64(5000) || m["dryRun"] != true {
			t.Errorf("body = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","enabled":true,"threshold":2000,"amount":5000,
			"effectiveAmount":5000,"defaultAmount":5000,"paymentMethodOnFile":true,
			"balance":1000,"chargesToday":0,"chargesThisMonth":0,"maxChargesPerDay":5,"maxChargesPerMonth":20}`)
	})

	enabled := true
	threshold := 2000
	amount := 5000
	cfg, err := c.SetAutoTopup(context.Background(), AutoTopupRequest{
		Enabled:   &enabled,
		Threshold: &threshold,
		Amount:    &amount,
		DryRun:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Enabled || cfg.Amount == nil || *cfg.Amount != 5000 {
		t.Errorf("config = %+v", cfg)
	}
}

func TestSetAutoTopupAmountOnly(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			io.WriteString(w, `{"status":"SUCCESS","enabled":false,"threshold":null,"amount":null,"effectiveAmount":0,"defaultAmount":5000,"paymentMethodOnFile":true,"balance":1000}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["amount"] != float64(10000) {
			t.Errorf("amount = %v", m["amount"])
		}
		if m["enabled"] != false {
			t.Errorf("enabled should carry current value: %v", m)
		}
		for _, k := range []string{"threshold", "dryRun"} {
			if _, ok := m[k]; ok {
				t.Errorf("body should omit %q: %v", k, m)
			}
		}
		io.WriteString(w, `{"status":"SUCCESS","enabled":false,"threshold":null,"amount":10000,"effectiveAmount":10000,"defaultAmount":5000,"paymentMethodOnFile":true,"balance":1000}`)
	})

	amount := 10000
	cfg, err := c.SetAutoTopup(context.Background(), AutoTopupRequest{Amount: &amount})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Enabled || cfg.Amount == nil || *cfg.Amount != 10000 || cfg.Threshold != nil {
		t.Errorf("config = %+v", cfg)
	}
}

func TestInvoices(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/account/invoices" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("year") != "2026" || q.Get("start") != "10" || q.Get("limit") != "25" {
			t.Errorf("query = %v", q)
		}
		io.WriteString(w, `{"status":"SUCCESS","invoices":[
			{"id":9913779,"date":"2026-09-30","state":"PAID","total_cents":1108,"total":"$11.08","itemCount":1,"domains":["example.com"],"url":"https://porkbun.com/account/invoices/9913779"}
		],"total":1,"start":10,"limit":25,"years":[2025,2026]}`)
	})

	res, err := c.Invoices(context.Background(), &InvoiceListOptions{Year: 2026, Start: 10, Limit: 25})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Invoices) != 1 || res.Invoices[0].ID != 9913779 || res.Invoices[0].Total != "$11.08" {
		t.Errorf("invoices = %+v", res.Invoices)
	}
	if res.Invoices[0].State != "PAID" || res.Invoices[0].ItemCount != 1 || res.Invoices[0].Domains[0] != "example.com" {
		t.Errorf("invoice summary = %+v", res.Invoices[0])
	}
	if res.Total != 1 || res.Start != 10 || res.Limit != 25 || len(res.Years) != 2 || res.Years[1] != 2026 {
		t.Errorf("page = %+v", res)
	}
}

func TestInvoice(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/account/invoice/9913779" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","invoice":{
			"id":9913779,"date":"2026-09-30","state":"PARTIALLY_REFUNDED",
			"billTo":{"company":"Example Co","name":"Max","address":"1 Main St","vat":null},
			"paymentMethods":["Visa ending in 4242"],
			"items":[{"domain":"example.com","product":"Domain Registration","type":"registration","years":1,"expires":"2027-09-30","status":"SUCCESS","price_cents":1108,"discount_cents":0,"tags":["PREMIUM"]}],
			"gross_cents":1108,"refunded_cents":100,"total_cents":1008,"total":"$10.08","currency":"USD",
			"url":"https://porkbun.com/account/invoices/9913779","pdfUrl":null,
			"downloadUrl":"https://example.com/dl","downloadExpires":"2026-09-30T12:00:00Z"}}`)
	})

	inv, err := c.Invoice(context.Background(), 9913779)
	if err != nil {
		t.Fatal(err)
	}
	if inv.ID != 9913779 || inv.State != "PARTIALLY_REFUNDED" || inv.TotalCents != 1008 || inv.GrossCents != 1108 || inv.RefundedCents != 100 {
		t.Errorf("invoice = %+v", inv)
	}
	if inv.BillTo.Company != "Example Co" || len(inv.PaymentMethods) != 1 {
		t.Errorf("billTo/payment = %+v", inv)
	}
	if len(inv.Items) != 1 || inv.Items[0].Years == nil || *inv.Items[0].Years != 1 || inv.Items[0].PriceCents != 1108 || inv.Items[0].Expires != "2027-09-30" {
		t.Errorf("items = %+v", inv.Items)
	}
	if inv.DownloadURL != "https://example.com/dl" || inv.DownloadExpires != "2026-09-30T12:00:00Z" {
		t.Errorf("download = %+v", inv)
	}
}

func TestInvoicePDF(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/account/invoicePdf/9913779" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","filename":"porkbun-invoice-9913779.pdf",
			"contentType":"application/pdf","sizeBytes":8,"contentBase64":"JVBERi0xLjQ=",
			"downloadUrl":"https://example.com/dl.pdf","downloadExpires":"2026-09-30T12:00:00Z"}`)
	})

	pdf, err := c.InvoicePDF(context.Background(), 9913779)
	if err != nil {
		t.Fatal(err)
	}
	if pdf.Filename != "porkbun-invoice-9913779.pdf" || pdf.ContentType != "application/pdf" || pdf.SizeBytes != 8 {
		t.Errorf("pdf = %+v", pdf)
	}
	if pdf.ContentBase64 != "JVBERi0xLjQ=" || pdf.DownloadURL != "https://example.com/dl.pdf" {
		t.Errorf("pdf content/download = %+v", pdf)
	}
}

func TestTopup(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/account/topup" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["amount"] != float64(2500) {
			t.Errorf("amount = %v", m["amount"])
		}
		if _, ok := m["dryRun"]; ok {
			t.Errorf("dryRun should be omitted: %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","message":"Topped up","charged":2500,"chargedDisplay":"$25.00",
			"balance":3500,"balanceDisplay":"$35.00","orderId":12345,"usedDefaultAmount":false,
			"chargesToday":2,"chargesThisMonth":4,"simulated":false,
			"card":{"type":"card","brand":"visa","last4":"4242","expMonth":1,"expYear":2030,"nickname":"work","usedBackup":true},
			"usedBackup":true,
			"declinedFirst":[{"type":"card","brand":"mastercard","last4":"1111","declineCode":"insufficient_funds"}]}`)
	})

	amount := 2500
	res, err := c.Topup(context.Background(), TopupOptions{Amount: &amount})
	if err != nil {
		t.Fatal(err)
	}
	if res.Charged != 2500 || res.Balance != 3500 || res.OrderID != 12345 || res.Message != "Topped up" {
		t.Errorf("result = %+v", res)
	}
	if !res.UsedBackup || res.Card == nil || res.Card.Last4 != "4242" || !res.Card.UsedBackup {
		t.Errorf("card = %+v", res.Card)
	}
	if len(res.DeclinedFirst) != 1 || res.DeclinedFirst[0].DeclineCode != "insufficient_funds" || res.DeclinedFirst[0].Brand != "mastercard" {
		t.Errorf("declined = %+v", res.DeclinedFirst)
	}
	if res.ChargesToday != 2 || res.ChargesThisMonth != 4 || res.UsedDefaultAmount || res.Simulated {
		t.Errorf("counters = %+v", res)
	}
}

func TestTopupDefault(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if _, ok := m["amount"]; ok {
			t.Errorf("amount should be omitted: %v", m)
		}
		if m["dryRun"] != true {
			t.Errorf("dryRun = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","charged":5000,"balance":6000,"usedDefaultAmount":true,"simulated":true}`)
	})

	res, err := c.Topup(context.Background(), TopupOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Charged != 5000 || !res.UsedDefaultAmount || !res.Simulated {
		t.Errorf("result = %+v", res)
	}
}

func TestTopupCrypto(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/account/topupCrypto" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["amount"] != float64(5000) || m["dryRun"] != true {
			t.Errorf("body = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","checkoutId":"cs_abc123","amount_cents":5000,
			"estimatedFee_cents":50,"estimatedCredit_cents":4950,"currency":"USDC","network":"base",
			"payUrl":"https://commerce.coinbase.com/charges/abc","x402Url":"https://x402.porkbun.com/pay/cs_abc123",
			"expiresAt":"2026-09-30T12:00:00Z","message":"Checkout created"}`)
	})

	res, err := c.TopupCrypto(context.Background(), 5000, true)
	if err != nil {
		t.Fatal(err)
	}
	if res.CheckoutID != "cs_abc123" || res.AmountCents != 5000 || res.EstimatedFeeCents != 50 || res.EstimatedCreditCents != 4950 {
		t.Errorf("result = %+v", res)
	}
	if res.Currency != "USDC" || res.Network != "base" || res.PayURL == "" || res.X402URL == "" || res.ExpiresAt == "" {
		t.Errorf("checkout = %+v", res)
	}
}

func TestTopupCryptoStatus(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/account/topupCryptoStatus/cs_abc123" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","checkoutId":"cs_abc123","state":"COMPLETED","credited":true,"balance_cents":4950,"balance":"$49.50"}`)
	})

	st, err := c.TopupCryptoStatus(context.Background(), "cs_abc123")
	if err != nil {
		t.Fatal(err)
	}
	if st.CheckoutID != "cs_abc123" || st.State != "COMPLETED" || !st.Credited || st.BalanceCents != 4950 || st.Balance != "$49.50" {
		t.Errorf("status = %+v", st)
	}
}

func TestTopupMpp(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/account/topupMpp" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["amount"] != float64(5000) {
			t.Errorf("amount = %v", m["amount"])
		}
		if _, ok := m["dryRun"]; ok {
			t.Errorf("dryRun should be omitted: %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","amount_cents":5000,"payUrl":"https://mpp.porkbun.com/pay/xyz",
			"expiresAt":"2026-09-30T12:15:00Z","protocol":"mpp","methods":["stripe"],"message":"Payment link created"}`)
	})

	res, err := c.TopupMpp(context.Background(), 5000, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.AmountCents != 5000 || res.PayURL == "" || res.ExpiresAt == "" || res.Protocol != "mpp" {
		t.Errorf("result = %+v", res)
	}
	if len(res.Methods) != 1 || res.Methods[0] != "stripe" {
		t.Errorf("methods = %v", res.Methods)
	}
}

func TestVerifyEmailSend(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/account/verifyEmail/send" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["apikey"] != "pk1_test" || m["secretapikey"] != "sk1_secret" {
			t.Errorf("credentials = %v", m)
		}
		if _, ok := m["code"]; ok {
			t.Errorf("unexpected code in body: %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","sent":true,"codeAlreadySent":false,"alreadyVerified":false,
			"sentTo":"o***@example.com","expiresInMinutes":4320,"retryAfterSeconds":600,"phoneVerified":false,"message":"Sent"}`)
	})

	res, err := c.VerifyEmailSend(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !res.Sent || res.CodeAlreadySent || res.AlreadyVerified || res.SentTo != "o***@example.com" {
		t.Errorf("result = %+v", res)
	}
	if res.ExpiresInMinutes != 4320 || res.RetryAfterSeconds != 600 || res.PhoneVerified {
		t.Errorf("details = %+v", res)
	}
}

func TestVerifyEmailConfirm(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/account/verifyEmail/confirm" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["code"] != "ABC123" {
			t.Errorf("code = %v", m["code"])
		}
		io.WriteString(w, `{"status":"SUCCESS","verified":true,"alreadyVerified":false,"phoneVerified":true,"message":"Verified"}`)
	})

	res, err := c.VerifyEmailConfirm(context.Background(), "ABC123")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Verified || res.AlreadyVerified || !res.PhoneVerified {
		t.Errorf("result = %+v", res)
	}
}

func TestVerifyPhoneSend(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/account/verifyPhone/send" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["channel"] != "call" || m["dryRun"] != true {
			t.Errorf("body = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","sent":true,"codeAlreadySent":false,"alreadyVerified":false,
			"channel":"call","sentTo":"+1 *** 42","expiresInMinutes":10,"retryAfterSeconds":600,"message":"Sent"}`)
	})

	res, err := c.VerifyPhoneSend(context.Background(), "call", true)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Sent || res.CodeAlreadySent || res.AlreadyVerified || res.Channel != "call" || res.SentTo != "+1 *** 42" {
		t.Errorf("result = %+v", res)
	}
	if res.ExpiresInMinutes != 10 || res.RetryAfterSeconds != 600 {
		t.Errorf("details = %+v", res)
	}
}

func TestVerifyPhoneSendOmitsEmptyChannel(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		for _, k := range []string{"channel", "dryRun"} {
			if _, ok := m[k]; ok {
				t.Errorf("body should omit %q: %v", k, m)
			}
		}
		io.WriteString(w, `{"status":"SUCCESS","sent":true,"channel":"sms"}`)
	})

	res, err := c.VerifyPhoneSend(context.Background(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Sent || res.Channel != "sms" {
		t.Errorf("result = %+v", res)
	}
}

func TestVerifyPhoneConfirm(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/account/verifyPhone/confirm" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(body, &m)
		if m["code"] != "123456" {
			t.Errorf("code = %v", m["code"])
		}
		io.WriteString(w, `{"status":"SUCCESS","verified":true,"alreadyVerified":false,"emailVerified":true,"message":"Verified"}`)
	})

	res, err := c.VerifyPhoneConfirm(context.Background(), "123456")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Verified || res.AlreadyVerified || !res.EmailVerified {
		t.Errorf("result = %+v", res)
	}
}
