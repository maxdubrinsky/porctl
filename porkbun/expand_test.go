package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestGlueDecodesPositionalTuples(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/getGlue/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","hosts":[
			["ns1.example.com",{"v4":["1.2.3.4"],"v6":["2001:db8::1"]}],
			["ns2.example.com",{"v4":["5.6.7.8"],"v6":[]}]
		]}`)
	})
	hosts, err := c.Domains.GetGlue(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 2 {
		t.Fatalf("len = %d, want 2", len(hosts))
	}
	if hosts[0].Host != "ns1.example.com" || len(hosts[0].V4) != 1 || hosts[0].V4[0] != "1.2.3.4" || hosts[0].V6[0] != "2001:db8::1" {
		t.Errorf("hosts[0] = %+v", hosts[0])
	}
	if hosts[1].Host != "ns2.example.com" || len(hosts[1].V6) != 0 {
		t.Errorf("hosts[1] = %+v", hosts[1])
	}
	if ips := hosts[0].IPs(); len(ips) != 2 || ips[0] != "1.2.3.4" || ips[1] != "2001:db8::1" {
		t.Errorf("IPs() = %v", ips)
	}
}

func TestDNSSECMapFlattensSorted(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/getDnssecRecords/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","records":{
			"22":{"keyTag":"22","alg":"13","digestType":"2","digest":"BB"},
			"11":{"keyTag":"11","alg":"8","digestType":"2","digest":"AA"}
		}}`)
	})
	recs, err := c.DNS.GetDNSSEC(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[0].KeyTag != "11" || recs[1].KeyTag != "22" {
		t.Fatalf("not sorted by keyTag: %+v", recs)
	}
	if recs[0].Algorithm != "8" || recs[0].Digest != "AA" {
		t.Errorf("recs[0] = %+v", recs[0])
	}
}

func TestURLForwardingDecodeAndAdd(t *testing.T) {
	var gotBody map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/domain/getUrlForwarding/example.com":
			io.WriteString(w, `{"status":"SUCCESS","forwards":[
				{"id":"42","subdomain":"","location":"https://d","type":"permanent","includePath":"no","wildcard":"yes"}
			]}`)
		case "/domain/addUrlForward/example.com":
			body, _ := io.ReadAll(r.Body)
			json.Unmarshal(body, &gotBody)
			io.WriteString(w, `{"status":"SUCCESS"}`)
		}
	})

	fwds, err := c.Domains.GetURLForwarding(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(fwds) != 1 || fwds[0].Subdomain != "" || fwds[0].IncludePath.Bool() || !fwds[0].Wildcard.Bool() {
		t.Errorf("forward decode = %+v", fwds[0])
	}

	_, err = c.Domains.AddURLForward(context.Background(), "example.com", URLForwardInput{
		Location: "https://x", Type: "temporary", IncludePath: true, Wildcard: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody["includePath"] != "yes" || gotBody["wildcard"] != "no" {
		t.Errorf("bool->yes/no translation wrong: %v", gotBody)
	}
}

func TestDomainGetAndSetAutoRenew(t *testing.T) {
	var arBody map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/domain/get/example.com":
			io.WriteString(w, `{"status":"SUCCESS","domain":{"domain":"example.com","status":"ACTIVE","tld":"com","autoRenew":"0","apiAccess":"1"}}`)
		case "/domain/updateAutoRenew/example.com":
			body, _ := io.ReadAll(r.Body)
			json.Unmarshal(body, &arBody)
			io.WriteString(w, `{"status":"SUCCESS"}`)
		}
	})

	d, err := c.Domains.Get(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if d.Domain != "example.com" || d.AutoRenew.Bool() || !d.APIAccess.Bool() {
		t.Errorf("domain detail = %+v", d)
	}

	if err := c.Domains.SetAutoRenew(context.Background(), "example.com", true); err != nil {
		t.Fatal(err)
	}
	if arBody["status"] != "on" {
		t.Errorf("auto-renew status = %v, want on", arBody["status"])
	}
}

func TestGlueDecodesObjectForm(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","glue":[
			{"host":"ns1.example.com","v4":["1.2.3.4"],"v6":[]}
		],"hosts":[]}`)
	})
	hosts, err := c.Domains.GetGlue(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 1 || hosts[0].Host != "ns1.example.com" || len(hosts[0].V4) != 1 || len(hosts[0].V6) != 0 {
		t.Errorf("glue = %+v", hosts)
	}
}

func TestDNSWarningsPropagated(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dns/create/example.com":
			io.WriteString(w, `{"status":"SUCCESS","id":7,"warnings":["delegated elsewhere"]}`)
		case "/dns/edit/example.com/7":
			io.WriteString(w, `{"status":"SUCCESS","warnings":["edit warning"]}`)
		case "/dns/delete/example.com/7":
			io.WriteString(w, `{"status":"SUCCESS","warnings":["delete warning"]}`)
		}
	})
	id, warnings, err := c.DNS.Create(context.Background(), "example.com", RecordInput{Type: "A", Content: "1.2.3.4"})
	if err != nil || id != "7" || len(warnings) != 1 || warnings[0] != "delegated elsewhere" {
		t.Fatalf("create = %q %v %v", id, warnings, err)
	}
	warnings, err = c.DNS.Edit(context.Background(), "example.com", "7", RecordInput{Type: "A", Content: "1.2.3.4"})
	if err != nil || len(warnings) != 1 || warnings[0] != "edit warning" {
		t.Fatalf("edit = %v %v", warnings, err)
	}
	warnings, err = c.DNS.Delete(context.Background(), "example.com", "7")
	if err != nil || len(warnings) != 1 || warnings[0] != "delete warning" {
		t.Fatalf("delete = %v %v", warnings, err)
	}
}

func TestURLForwardingMaskedAndRedirectType(t *testing.T) {
	var gotBody map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/domain/getUrlForwarding/example.com":
			io.WriteString(w, `{"status":"SUCCESS","forwards":[
				{"id":"1","subdomain":"","location":"https://d","type":"masked","redirectType":"masked","includePath":"no","wildcard":"no"}
			]}`)
		case "/domain/addUrlForward/example.com":
			body, _ := io.ReadAll(r.Body)
			json.Unmarshal(body, &gotBody)
			io.WriteString(w, `{"status":"SUCCESS"}`)
		}
	})
	fwds, err := c.Domains.GetURLForwarding(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(fwds) != 1 || fwds[0].Type != "masked" || fwds[0].RedirectType != "masked" {
		t.Errorf("forward = %+v", fwds)
	}
	_, err = c.Domains.AddURLForward(context.Background(), "example.com", URLForwardInput{
		Location: "https://x", Type: "temporary", RedirectType: "307",
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody["redirectType"] != "307" {
		t.Errorf("redirectType not sent: %v", gotBody)
	}
}

func TestPingAccountAndScopes(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","yourIp":"1.2.3.4","credentialsValid":true,"account":"max","scopes":["read","dns"],"domains":["example.com"]}`)
	})
	got, err := c.Ping(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Account != "max" || len(got.Scopes) != 2 || len(got.Domains) != 1 {
		t.Errorf("ping = %+v", got)
	}
}

func TestPricingUnsupported(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","pricing":{"com":{"registration":"10","renewal":"10","transfer":"10"}},"unsupported":["nope"]}`)
	})
	pricing, unsupported, err := c.Pricing.Get(context.Background(), "com", "nope")
	if err != nil {
		t.Fatal(err)
	}
	if len(pricing) != 1 || len(unsupported) != 1 || unsupported[0] != "nope" {
		t.Errorf("pricing=%v unsupported=%v", pricing, unsupported)
	}
}

func TestCheckDomainNewFields(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"SUCCESS","response":{"avail":"no","price":"12.00","inYourAccount":true,"note":"renewal","aftermarketSearch":"/aftermarket/search?query=x.com","minDuration":2,"idnLanguages":[{"name":"French","code":"FRE"}]}}`)
	})
	res, err := c.Domains.Check(context.Background(), "x.com")
	if err != nil {
		t.Fatal(err)
	}
	if !res.InYourAccount || res.Note != "renewal" || res.MinDuration != 2 || len(res.IDNLanguages) != 1 || res.AftermarketSearch == "" {
		t.Errorf("check = %+v", res)
	}
}
