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

	err = c.Domains.AddURLForward(context.Background(), "example.com", URLForwardInput{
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
