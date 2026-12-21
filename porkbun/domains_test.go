package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func domainTestBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	if r.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", r.Method)
	}
	var m map[string]any
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	return m
}

func domainTestGet(t *testing.T, r *http.Request, wantPath string) {
	t.Helper()
	if r.Method != http.MethodGet {
		t.Errorf("method = %s, want GET", r.Method)
	}
	if r.URL.Path != wantPath {
		t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
	}
}

func TestDomainCheckBulk(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/checkDomain" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = domainTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","checked":2,"domains":{
			"example.com":{"avail":"yes","type":"registration","price":"11.08","regularPrice":"11.08","premium":"no","minDuration":1,"idnLanguages":[{"name":"French","code":"FRE"}],"inYourAccount":false,"aftermarketSearch":"/aftermarket/search?query=example.com","note":"ok","additional":{"premium":true}},
			"example.net":{"avail":"no","price":"12.00","premium":"yes","inYourAccount":true}
		},"unresolved":["slow.dev"],"invalid":[{"domain":"bad..com","reason":"INVALID_DOMAIN"}],"limits":{"used":2,"countedIn":"domains"}}`)
	})

	res, err := c.Domains.CheckBulk(context.Background(), []string{"example.com", "example.net"})
	if err != nil {
		t.Fatal(err)
	}
	domains, ok := got["domains"].([]any)
	if !ok || len(domains) != 2 || domains[0] != "example.com" || domains[1] != "example.net" {
		t.Errorf("request domains = %v", got["domains"])
	}
	if res.Checked != 2 {
		t.Errorf("checked = %d, want 2", res.Checked)
	}
	com := res.Domains["example.com"]
	if !com.Available || com.Type != "registration" || com.Price != "11.08" || com.Premium || com.MinDuration != 1 || com.InYourAccount || com.Note != "ok" || com.AftermarketSearch == "" || len(com.IDNLanguages) != 1 {
		t.Errorf("example.com = %+v", com)
	}
	if com.Additional["premium"] != true {
		t.Errorf("additional = %v", com.Additional)
	}
	net := res.Domains["example.net"]
	if net.Available || !net.Premium || !net.InYourAccount {
		t.Errorf("example.net = %+v", net)
	}
	if len(res.Unresolved) != 1 || res.Unresolved[0] != "slow.dev" {
		t.Errorf("unresolved = %v", res.Unresolved)
	}
	if len(res.Invalid) != 1 || res.Invalid[0]["reason"] != "INVALID_DOMAIN" || res.Invalid[0]["domain"] != "bad..com" {
		t.Errorf("invalid = %v", res.Invalid)
	}
	if res.Limits["countedIn"] != "domains" {
		t.Errorf("limits = %v", res.Limits)
	}
}

func TestDomainGetContacts(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		domainTestGet(t, r, "/domain/getContacts/example.com")
		io.WriteString(w, `{"status":"SUCCESS","contacts":{
			"registrant":{"firstName":"Ada","lastName":"Lovelace","organization":"Analytical Engines","address1":"1 Countess Rd","city":"London","state":"","postalCode":"NW5 1AA","country":"GB","phone":"2071234567","phoneCountryCode":"44","email":"ada@example.com"},
			"admin":{"firstName":"Grace","lastName":"Hopper","address1":"1 Navy Way","city":"Arlington","postalCode":"22201","country":"US","phone":"5551234567","phoneCountryCode":"1","email":"grace@example.com"},
			"tech":{"firstName":"Alan","lastName":"Turing","address1":"2 Park St","city":"London","postalCode":"W1K 6PA","country":"GB","phone":"2076543210","phoneCountryCode":"44","email":"alan@example.com"},
			"billing":{"firstName":"Billing","lastName":"Team","address1":"3 Main St","city":"Austin","postalCode":"73301","country":"US","phone":"5550000000","phoneCountryCode":"1","email":"billing@example.com"}
		}}`)
	})

	contacts, err := c.Domains.GetContacts(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if contacts.Registrant == nil || contacts.Registrant.FirstName != "Ada" || contacts.Registrant.LastName != "Lovelace" || contacts.Registrant.Email != "ada@example.com" || contacts.Registrant.PhoneCountryCode != "44" {
		t.Errorf("registrant = %+v", contacts.Registrant)
	}
	if contacts.Admin == nil || contacts.Admin.FirstName != "Grace" || contacts.Tech == nil || contacts.Tech.FirstName != "Alan" || contacts.Billing == nil || contacts.Billing.FirstName != "Billing" {
		t.Errorf("contacts = %+v", contacts)
	}
}

func TestDomainUpdateContacts(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/updateContacts/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = domainTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","message":"contacts updated","registrantChanged":true,"warnings":["material change recorded"]}`)
	})

	res, err := c.Domains.UpdateContacts(context.Background(), "example.com", UpdateContactsInput{
		Contacts: &DomainContacts{Registrant: &DomainContact{
			FirstName:        "Ada",
			LastName:         "Lovelace",
			Organization:     "Analytical Engines",
			Address1:         "1 Countess Rd",
			City:             "London",
			PostalCode:       "NW5 1AA",
			Country:          "GB",
			Phone:            "2071234567",
			PhoneCountryCode: "44",
			Email:            "ada@example.com",
		}},
		DryRun:                  true,
		AddressValidationChoice: "accept_suggestion",
	})
	if err != nil {
		t.Fatal(err)
	}
	contactsBody, ok := got["contacts"].(map[string]any)
	if !ok {
		t.Fatalf("contacts body = %v", got["contacts"])
	}
	reg, ok := contactsBody["registrant"].(map[string]any)
	if !ok {
		t.Fatalf("registrant body = %v", contactsBody["registrant"])
	}
	if reg["firstName"] != "Ada" || reg["lastName"] != "Lovelace" || reg["organization"] != "Analytical Engines" || reg["email"] != "ada@example.com" || reg["phoneCountryCode"] != "44" {
		t.Errorf("registrant = %v", reg)
	}
	if _, ok := contactsBody["admin"]; ok {
		t.Errorf("unexpected admin role in body: %v", contactsBody)
	}
	if got["dryRun"] != true || got["addressValidationChoice"] != "accept_suggestion" {
		t.Errorf("dry-run fields = %v", got)
	}
	if !res.RegistrantChanged.Bool() || res.Message != "contacts updated" || len(res.Warnings) != 1 {
		t.Errorf("result = %+v", res)
	}

	res, err = c.Domains.UpdateContacts(context.Background(), "example.com", UpdateContactsInput{
		Contact: &DomainContact{
			FirstName:        "Grace",
			Address1:         "1 Navy Way",
			City:             "Arlington",
			PostalCode:       "22201",
			Country:          "US",
			Phone:            "5551234567",
			PhoneCountryCode: "1",
			Email:            "grace@example.com",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["contact"].(map[string]any); !ok {
		t.Errorf("contact body missing: %v", got)
	}
	if _, ok := got["contacts"]; ok {
		t.Errorf("unexpected contacts key in single-contact body: %v", got)
	}
	if _, ok := got["dryRun"]; ok {
		t.Errorf("dryRun should be omitted when false: %v", got)
	}
	if _, ok := got["addressValidationChoice"]; ok {
		t.Errorf("addressValidationChoice should be omitted when empty: %v", got)
	}
	if !res.RegistrantChanged.Bool() {
		t.Errorf("registrantChanged = %v", res.RegistrantChanged.Bool())
	}
}

func TestDomainGetRegistrationRequirements(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		domainTestGet(t, r, "/domain/getRegistrationRequirements/us")
		io.WriteString(w, `{"status":"SUCCESS","tld":"us","apiRegisterable":false,"registrationDurationYears":1,"maxRegistrationYears":10,"whoisPrivacySupported":true,"requiresValidatedAddress":true,"registrantOnly":false,"requestSchema":{"type":"object","required":["cost"]},"registryRequirements":{"x-policyNote":"nexus required"},"notApiRegisterableReason":"registry eligibility data required"}`)
	})

	req, err := c.Domains.GetRegistrationRequirements(context.Background(), "us")
	if err != nil {
		t.Fatal(err)
	}
	if req.TLD != "us" || req.APIRegisterable.Bool() || req.RegistrationDurationYears.Int() != 1 {
		t.Errorf("requirements = %+v", req)
	}
	if req.MaxRegistrationYears == nil || req.MaxRegistrationYears.Int() != 10 {
		t.Errorf("maxRegistrationYears = %v", req.MaxRegistrationYears)
	}
	if !req.WhoisPrivacySupported.Bool() || !req.RequiresValidatedAddress.Bool() || req.RegistrantOnly.Bool() {
		t.Errorf("flags = %+v", req)
	}
	if req.RequestSchema["type"] != "object" || req.RegistryRequirements["x-policyNote"] != "nexus required" || req.NotAPIRegisterableReason != "registry eligibility data required" {
		t.Errorf("schemas/reason = %+v", req)
	}
}

func TestDomainGetRegistrationRequirementsNullableFields(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		domainTestGet(t, r, "/domain/getRegistrationRequirements/com")
		io.WriteString(w, `{"status":"SUCCESS","tld":"com","apiRegisterable":true,"registrationDurationYears":1,"maxRegistrationYears":null,"whoisPrivacySupported":true,"requiresValidatedAddress":false,"registrantOnly":false,"requestSchema":{},"registryRequirements":null}`)
	})
	req, err := c.Domains.GetRegistrationRequirements(context.Background(), "com")
	if err != nil {
		t.Fatal(err)
	}
	if req.MaxRegistrationYears != nil || req.RegistryRequirements != nil {
		t.Errorf("nullable fields = %+v", req)
	}
}

func TestDomainGetTransferSetup(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		domainTestGet(t, r, "/domain/getTransferSetup/example.com")
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","transfer":{"id":7,"status":"PENDINGDNS"},"held":1,"zoneReady":1,"recordCount":3,"delegation":{"nameservers":["ns1.old.example"]},"dnssec":0,"nextStep":{"action":"startTransfer"},"porkbunNameservers":["curitiba.ns.porkbun.com","fortaleza.ns.porkbun.com"]}`)
	})

	setup, err := c.Domains.GetTransferSetup(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if setup.Domain != "example.com" || setup.Held.Int() != 1 || setup.ZoneReady.Int() != 1 || setup.RecordCount.Int() != 3 || setup.DNSSEC.Int() != 0 {
		t.Errorf("setup = %+v", setup)
	}
	if setup.Transfer["status"] != "PENDINGDNS" || setup.Delegation["nameservers"] == nil || setup.NextStep["action"] != "startTransfer" {
		t.Errorf("setup maps = %+v", setup)
	}
	if len(setup.PorkbunNameservers) != 2 || setup.PorkbunNameservers[0] != "curitiba.ns.porkbun.com" {
		t.Errorf("nameservers = %v", setup.PorkbunNameservers)
	}
}

func TestDomainPrepareTransfer(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/prepareTransfer/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = domainTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","zoneReady":true,"recordCount":0,"message":"zone ready","porkbunNameservers":["curitiba.ns.porkbun.com"],"warnings":["zone created"]}`)
	})

	res, err := c.Domains.PrepareTransfer(context.Background(), "example.com", TransferPrepareOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if got["dryRun"] != true {
		t.Errorf("dryRun = %v, want true", got["dryRun"])
	}
	if !res.ZoneReady.Bool() || res.RecordCount.Int() != 0 || res.Domain != "example.com" || res.Message != "zone ready" || len(res.PorkbunNameservers) != 1 || len(res.Warnings) != 1 {
		t.Errorf("result = %+v", res)
	}

	if _, err := c.Domains.PrepareTransfer(context.Background(), "example.com", TransferPrepareOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["dryRun"]; ok {
		t.Errorf("dryRun should be omitted when false: %v", got)
	}
}

func TestDomainStartTransfer(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/startTransfer/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = domainTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","message":"transfer released","warnings":["released"]}`)
	})

	res, err := c.Domains.StartTransfer(context.Background(), "example.com", TransferStartOptions{Force: true, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if got["force"] != true || got["dryRun"] != true {
		t.Errorf("body = %v", got)
	}
	if res.Domain != "example.com" || res.Message != "transfer released" || len(res.Warnings) != 1 {
		t.Errorf("result = %+v", res)
	}

	if _, err := c.Domains.StartTransfer(context.Background(), "example.com", TransferStartOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["force"]; ok {
		t.Errorf("force should be omitted when false: %v", got)
	}
	if _, ok := got["dryRun"]; ok {
		t.Errorf("dryRun should be omitted when false: %v", got)
	}
}

func TestDomainCancelTransfer(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/cancelTransfer/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = domainTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","cancelled":true,"previousStatus":"PENDING","transferStatus":"CANCELLED","withdrawnAtRegistry":true,"registryResultCode":"0","registryCode":"1000","refunded":true,"refundAmount":973,"orderId":12345,"message":"transfer cancelled and refunded","warnings":["refund issued"]}`)
	})

	res, err := c.Domains.CancelTransfer(context.Background(), "example.com", TransferCancelOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if got["dryRun"] != true {
		t.Errorf("dryRun = %v, want true", got["dryRun"])
	}
	if !res.Cancelled.Bool() || res.PreviousStatus != "PENDING" || res.TransferStatus != "CANCELLED" || !res.WithdrawnAtRegistry.Bool() {
		t.Errorf("result = %+v", res)
	}
	if res.RegistryResultCode != "0" || res.RegistryCode != "1000" || !res.Refunded.Bool() || res.RefundAmount.Int() != 973 || res.OrderID.Int() != 12345 {
		t.Errorf("result = %+v", res)
	}
	if res.Message != "transfer cancelled and refunded" || len(res.Warnings) != 1 {
		t.Errorf("message/warnings = %+v", res)
	}
}

func TestDomainUpdateTransferAuthCode(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/updateTransferAuthCode/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = domainTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","authCodeValid":true,"previousStatus":"AUTHCODE_FAILED","transferStatus":"PENDING","message":"auth code replaced","warnings":["requeued"]}`)
	})

	res, err := c.Domains.UpdateTransferAuthCode(context.Background(), "example.com", "EPP-123", TransferAuthCodeOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if got["authCode"] != "EPP-123" || got["dryRun"] != true {
		t.Errorf("body = %v", got)
	}
	if !res.AuthCodeValid.Bool() || res.PreviousStatus != "AUTHCODE_FAILED" || res.TransferStatus != "PENDING" || res.Message != "auth code replaced" || len(res.Warnings) != 1 {
		t.Errorf("result = %+v", res)
	}
}
