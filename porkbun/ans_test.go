package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func ansBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	body, _ := io.ReadAll(r.Body)
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Errorf("request body not JSON: %v", err)
		return nil
	}
	if m["apikey"] != "pk1_test" || m["secretapikey"] != "sk1_secret" {
		t.Errorf("credentials not injected: %v", m)
	}
	return m
}

func TestANSListAll(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/listAll" {
			t.Errorf("%s %s, want POST /ans/listAll", r.Method, r.URL.Path)
		}
		ansBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","agents":[
			{"agentId":"a1","ansName":"ans://v1.0.0.one.example.com","host":"one.example.com","version":"1.0.0","status":"ACTIVE","certExpires":"2027-01-01T00:00:00Z","createdAt":"2026-01-01T00:00:00Z"},
			{"agentId":"a2","ansName":"ans://v1.0.0.two.example.com","host":"two.example.com","version":"1.0.0","status":"PENDING_DNS","certExpires":null,"createdAt":null}
		]}`)
	})

	agents, err := c.ANS.ListAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 2 {
		t.Fatalf("len = %d, want 2", len(agents))
	}
	if agents[0].AgentID != "a1" || agents[0].Status != "ACTIVE" || agents[0].CertExpires != "2027-01-01T00:00:00Z" {
		t.Errorf("agents[0] = %+v", agents[0])
	}
	if agents[1].AgentID != "a2" || agents[1].Status != "PENDING_DNS" || agents[1].CertExpires != "" {
		t.Errorf("agents[1] = %+v", agents[1])
	}
}

func TestANSGet(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/get/f746e778-9c72-410d-9177-e0d43fd78f0b" {
			t.Errorf("%s %s, want POST /ans/get/<id>", r.Method, r.URL.Path)
		}
		ansBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","agent":{"agentId":"f746e778-9c72-410d-9177-e0d43fd78f0b","ansName":"ans://v1.0.0.myagent.example.com","host":"myagent.example.com","version":"1.0.0","status":"ACTIVE"}}`)
	})

	agent, err := c.ANS.Get(context.Background(), "f746e778-9c72-410d-9177-e0d43fd78f0b")
	if err != nil {
		t.Fatal(err)
	}
	if agent.AgentID != "f746e778-9c72-410d-9177-e0d43fd78f0b" || agent.Host != "myagent.example.com" || agent.Status != "ACTIVE" {
		t.Errorf("agent = %+v", agent)
	}
}

func TestANSCheck(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/check/agent-1" {
			t.Errorf("%s %s, want POST /ans/check/agent-1", r.Method, r.URL.Path)
		}
		ansBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","verdict":"PASS","proofs":{"identity":"pass","liveness":"pass","possession":"unknown"},"log":{"host":"tl.ans.porkbun.com","registry":"Porkbun"},"checks":[{"id":"server_cert","label":"Server certificate","result":"pass","severity":"verdict","detail":"chain ok"},{"id":"dns_records","label":"Sealed DNS records","result":"skip","severity":"evidence","detail":null}],"warnings":["dnssec not enabled"],"dnssecOffer":"example.com"}`)
	})

	res, err := c.ANS.Check(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != "PASS" || res.Proofs.Identity != "pass" || res.Proofs.Possession != "unknown" {
		t.Errorf("res = %+v", res)
	}
	if res.Log == nil || res.Log.Host != "tl.ans.porkbun.com" || res.Log.Registry != "Porkbun" {
		t.Errorf("log = %+v", res.Log)
	}
	if len(res.Checks) != 2 || res.Checks[0].ID != "server_cert" || res.Checks[0].Severity != "verdict" || res.Checks[1].Detail != "" {
		t.Errorf("checks = %+v", res.Checks)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "dnssec not enabled" || res.DNSSECOffer != "example.com" {
		t.Errorf("warnings = %v dnssecOffer = %q", res.Warnings, res.DNSSECOffer)
	}
}

func TestANSCertificates(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/certificates/agent-1" {
			t.Errorf("%s %s, want POST /ans/certificates/agent-1", r.Method, r.URL.Path)
		}
		ansBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","agentId":"agent-1","ansName":"ans://v1.0.0.myagent.example.com","identityRootUrl":"https://tl.ans.porkbun.com/ca/identity-root.pem","identityCertificates":[{"fingerprint":"abcdef","certificatePEM":"-----BEGIN CERTIFICATE-----\nMII\n-----END CERTIFICATE-----","chainPEM":null,"x5c":"MIID","keyType":"EC prime256v1","signsWith":"ES256","validFrom":"2026-01-01T00:00:00Z","validTo":"2027-01-01T00:00:00Z","serialNumber":"01","issuer":"CN=ANS Identity Root","newest":true}],"note":"newest first"}`)
	})

	res, err := c.ANS.Certificates(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if res.AgentID != "agent-1" || res.AnsName != "ans://v1.0.0.myagent.example.com" || res.IdentityRootURL != "https://tl.ans.porkbun.com/ca/identity-root.pem" {
		t.Errorf("res = %+v", res)
	}
	if len(res.IdentityCertificates) != 1 {
		t.Fatalf("certs = %d, want 1", len(res.IdentityCertificates))
	}
	cert := res.IdentityCertificates[0]
	if cert.Fingerprint != "abcdef" || cert.X5C != "MIID" || cert.SignsWith != "ES256" || !cert.Newest || cert.ChainPEM != "" {
		t.Errorf("cert = %+v", cert)
	}
	if res.Note != "newest first" {
		t.Errorf("note = %q", res.Note)
	}
}

func TestANSVerifyHost(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/ans/verifyHost/myagent.example.com" {
			t.Errorf("%s %s, want POST /ans/verifyHost/myagent.example.com", r.Method, r.URL.Path)
		}
		if calls == 1 && r.URL.Query().Get("version") != "1.0.0" {
			t.Errorf("version = %q, want 1.0.0", r.URL.Query().Get("version"))
		}
		if calls == 2 && r.URL.Query().Has("version") {
			t.Errorf("version should be omitted, got %q", r.URL.Query().Get("version"))
		}
		ansBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","host":"myagent.example.com","verdict":"PASS","proofs":{"identity":"pass","liveness":"pass","possession":"pass"},"log":{"host":"tl.ans.porkbun.com","registry":"Porkbun"},"ansName":"ans://v1.0.0.myagent.example.com","agentId":"agent-1","agentStatus":"ACTIVE","agentUrl":"https://myagent.example.com/mcp","endpoints":[{"profile":"ANS_TXT","protocol":"MCP","url":"https://myagent.example.com/mcp","port":443,"metadataUrl":"https://myagent.example.com/card.json"}],"expiresAt":"2027-01-01T00:00:00Z","identityCerts":[{"fingerprint":"abcd","notAfter":"2027-01-01T00:00:00Z","type":"X509-OV-CLIENT"}],"checks":[{"id":"badge","label":"Badge","result":"pass","severity":"verdict","detail":"ok"}],"warnings":[],"checkedAt":"2026-11-16 19:30:00 UTC","publicData":true,"cached":false}`)
	})

	res, err := c.ANS.VerifyHost(context.Background(), "myagent.example.com", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if res.Host != "myagent.example.com" || res.Verdict != "PASS" || res.Proofs.Possession != "pass" {
		t.Errorf("res = %+v", res)
	}
	if res.AgentID != "agent-1" || res.AgentStatus != "ACTIVE" || res.AgentURL != "https://myagent.example.com/mcp" {
		t.Errorf("agent fields = %+v", res)
	}
	if len(res.Endpoints) != 1 || res.Endpoints[0].Profile != "ANS_TXT" || res.Endpoints[0].Port == nil || *res.Endpoints[0].Port != 443 {
		t.Errorf("endpoints = %+v", res.Endpoints)
	}
	if len(res.IdentityCerts) != 1 || res.IdentityCerts[0].Fingerprint != "abcd" || res.IdentityCerts[0].Type != "X509-OV-CLIENT" {
		t.Errorf("identityCerts = %+v", res.IdentityCerts)
	}
	if !res.PublicData || res.Cached || res.CheckedAt != "2026-11-16 19:30:00 UTC" {
		t.Errorf("meta = %+v", res)
	}

	if _, err := c.ANS.VerifyHost(context.Background(), "myagent.example.com", ""); err != nil {
		t.Fatal(err)
	}
}

func TestANSVerifyArtifact(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/ans/verifyArtifact" {
			t.Errorf("%s %s, want POST /ans/verifyArtifact", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("url") != "https://example.com/guides/brewing.html" {
			t.Errorf("url = %q", q.Get("url"))
		}
		if calls == 1 && q.Get("fresh") != "1" {
			t.Errorf("fresh = %q, want 1", q.Get("fresh"))
		}
		if calls == 2 && q.Has("fresh") {
			t.Errorf("fresh should be omitted, got %q", q.Get("fresh"))
		}
		ansBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","url":"https://example.com/guides/brewing.html","provenance":"verified","discoveredVia":"marker","manifestUrl":"https://example.com/.well-known/apm.json","sha256":"11","expectedSha256":"11","signedBy":{"ansName":"ans://v1.0.0.myagent.example.com"},"manifestSignedBy":null,"identicalTo":null,"superseded":false,"pendingPublish":false,"agent":{"ansName":"ans://v1.0.0.myagent.example.com"},"manifest":{"version":"1"},"warnings":["cache miss"],"checkedAt":"2026-11-16 19:30:00 UTC","publicData":true,"cached":false}`)
	})

	res, err := c.ANS.VerifyArtifact(context.Background(), "https://example.com/guides/brewing.html", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Provenance != "verified" || res.DiscoveredVia != "marker" || res.SHA256 != "11" || res.ExpectedSHA256 != "11" {
		t.Errorf("res = %+v", res)
	}
	if res.SignedBy == nil || res.ManifestSignedBy != nil || res.Agent == nil || res.Manifest == nil {
		t.Errorf("object fields = %+v", res)
	}
	if len(res.Warnings) != 1 || res.Superseded || res.PendingPublish || !res.PublicData {
		t.Errorf("meta = %+v", res)
	}

	if _, err := c.ANS.VerifyArtifact(context.Background(), "https://example.com/guides/brewing.html", false); err != nil {
		t.Fatal(err)
	}
}

func TestANSVerifyManifest(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/verifyManifest" {
			t.Errorf("%s %s, want POST /ans/verifyManifest", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("url") != "https://example.com/.well-known/apm.json" {
			t.Errorf("url = %q", q.Get("url"))
		}
		if q.Get("checkArtifacts") != "0" || q.Get("fresh") != "1" {
			t.Errorf("query = %v", q)
		}
		ansBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","authentic":true,"inconclusive":false,"manifestSha256":"22","manifestBytes":512,"artifactsOk":false,"pendingPublish":false,"superseded":false,"signedBy":{"ansName":"ans://v1.0.0.myagent.example.com","fingerprint":"fp1"},"agent":{"host":"myagent.example.com","ansName":"ans://v1.0.0.myagent.example.com","agentId":"agent-1"},"agentLive":true,"agentStatus":"ACTIVE","agentVerdict":"PASS","checks":[{"id":"signature","label":"Signature","result":"pass","detail":"ok"}],"artifacts":[{"name":"guide","href":"https://example.com/guide.html","expected":"aa","actual":"bb","result":"fail","detail":"hash mismatch"}],"warnings":["artifact changed"],"checkedAt":"2026-11-16 19:30:00 UTC","publicData":true,"cached":false}`)
	})

	check := false
	res, err := c.ANS.VerifyManifest(context.Background(), ANSVerifyManifestInput{
		URL:            "https://example.com/.well-known/apm.json",
		CheckArtifacts: &check,
		Fresh:          true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Authentic || res.Inconclusive || res.ArtifactsOK == nil || *res.ArtifactsOK {
		t.Errorf("verdict fields = %+v", res)
	}
	if res.AgentLive == nil || !*res.AgentLive || res.AgentStatus != "ACTIVE" || res.AgentVerdict != "PASS" {
		t.Errorf("agent fields = %+v", res)
	}
	if res.ManifestBytes == nil || *res.ManifestBytes != 512 || res.ManifestSHA256 != "22" {
		t.Errorf("manifest fields = %+v", res)
	}
	if res.SignedBy == nil || res.SignedBy.Fingerprint != "fp1" || res.Agent == nil || res.Agent.AgentID != "agent-1" {
		t.Errorf("signer/agent = %+v %+v", res.SignedBy, res.Agent)
	}
	if len(res.Checks) != 1 || res.Checks[0].ID != "signature" || len(res.Artifacts) != 1 || res.Artifacts[0].Result != "fail" {
		t.Errorf("checks/artifacts = %+v %+v", res.Checks, res.Artifacts)
	}
	if len(res.Warnings) != 1 || res.Superseded || res.PendingPublish || res.Cached || !res.PublicData {
		t.Errorf("meta = %+v", res)
	}
}

func TestANSSearch(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/search" {
			t.Errorf("%s %s, want POST /ans/search", r.Method, r.URL.Path)
		}
		m := ansBody(t, r)
		if m["query"] != "domain search" || m["pageSize"] != float64(10) || m["pageToken"] != "tok1" {
			t.Errorf("body = %v", m)
		}
		tags, ok := m["tags"].([]any)
		if !ok || len(tags) != 1 || tags[0] != "domains" {
			t.Errorf("tags = %v", m["tags"])
		}
		caps, ok := m["capabilities"].([]any)
		if !ok || len(caps) != 1 || caps[0] != "domain_search" {
			t.Errorf("capabilities = %v", m["capabilities"])
		}
		io.WriteString(w, `{"status":"SUCCESS","results":[{"ansName":"ans://v1.0.0.myagent.example.com","displayName":"My Agent","description":"Finds domains","version":"1.0.0","type":"MCP","agentUrl":"https://myagent.example.com/mcp","capabilities":[{"name":"domain_search","tags":["domains"]}],"tags":["domains","search"],"updatedAt":"2026-11-16T19:30:00Z","score":7}],"pageToken":"next-1"}`)
	})

	res, err := c.ANS.Search(context.Background(), ANSSearchInput{
		Query:        "domain search",
		Tags:         []string{"domains"},
		Capabilities: []string{"domain_search"},
		PageSize:     10,
		PageToken:    "tok1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Results) != 1 {
		t.Fatalf("results = %d, want 1", len(res.Results))
	}
	item := res.Results[0]
	if item.AnsName != "ans://v1.0.0.myagent.example.com" || item.DisplayName != "My Agent" || item.AgentURL != "https://myagent.example.com/mcp" || item.Score.Int() != 7 {
		t.Errorf("item = %+v", item)
	}
	if len(item.Tags) != 2 || len(item.Capabilities) != 1 {
		t.Errorf("tags/caps = %+v %+v", item.Tags, item.Capabilities)
	}
	if res.PageToken == nil || *res.PageToken != "next-1" {
		t.Errorf("pageToken = %v", res.PageToken)
	}
}

func TestANSRegister(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/register" {
			t.Errorf("%s %s, want POST /ans/register", r.Method, r.URL.Path)
		}
		m := ansBody(t, r)
		want := map[string]any{
			"endpointUrl":          "https://myagent.example.com/mcp",
			"identityCsrPEM":       "CSR-PEM",
			"version":              "1.2.3",
			"protocol":             "MCP",
			"displayName":          "My Agent",
			"description":          "Finds domains",
			"metaDataUrl":          "https://myagent.example.com/card.json",
			"agentHost":            "myagent.example.com",
			"serverCertificatePEM": "CERT-PEM",
			"dryRun":               true,
		}
		for k, v := range want {
			if m[k] != v {
				t.Errorf("%s = %v, want %v", k, m[k], v)
			}
		}
		transports, ok := m["transports"].([]any)
		if !ok || len(transports) != 1 || transports[0] != "STREAMABLE-HTTP" {
			t.Errorf("transports = %v", m["transports"])
		}
		caps, ok := m["capabilities"].([]any)
		if !ok || len(caps) != 1 || caps[0] != "domain_search: domains, search" {
			t.Errorf("capabilities = %v", m["capabilities"])
		}
		io.WriteString(w, `{"status":"SUCCESS","agentStatus":"PENDING_VALIDATION","agentId":"agent-9","ansName":"ans://v1.2.3.myagent.example.com","dnsResults":[{"name":"_acme-challenge.myagent.example.com","type":"TXT","value":"token","published":true,"message":"published"}],"warnings":["experimental"]}`)
	})

	res, err := c.ANS.Register(context.Background(), ANSRegisterInput{
		EndpointURL:          "https://myagent.example.com/mcp",
		IdentityCSRPEM:       "CSR-PEM",
		Version:              "1.2.3",
		Protocol:             "MCP",
		DisplayName:          "My Agent",
		Description:          "Finds domains",
		Capabilities:         []string{"domain_search: domains, search"},
		MetaDataURL:          "https://myagent.example.com/card.json",
		Transports:           []string{"STREAMABLE-HTTP"},
		AgentHost:            "myagent.example.com",
		ServerCertificatePEM: "CERT-PEM",
		DryRun:               true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.AgentStatus != "PENDING_VALIDATION" || res.AgentID != "agent-9" || res.AnsName != "ans://v1.2.3.myagent.example.com" {
		t.Errorf("res = %+v", res)
	}
	if len(res.DNSResults) != 1 || res.DNSResults[0].Name != "_acme-challenge.myagent.example.com" || !res.DNSResults[0].Published {
		t.Errorf("dnsResults = %+v", res.DNSResults)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "experimental" {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestANSAdvance(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/ans/advance/agent-1" {
			t.Errorf("%s %s, want POST /ans/advance/agent-1", r.Method, r.URL.Path)
		}
		m := ansBody(t, r)
		if calls == 1 {
			if m["dryRun"] != true {
				t.Errorf("dryRun = %v, want true", m["dryRun"])
			}
		} else if _, ok := m["dryRun"]; ok {
			t.Errorf("dryRun should be omitted, got %v", m["dryRun"])
		}
		io.WriteString(w, `{"status":"SUCCESS","agentStatus":"PENDING_DNS","dnsResults":[{"name":"_ans.myagent.example.com","type":"TXT","value":"v=ans1","published":false,"message":"add at your DNS host"}]}`)
	})

	res, err := c.ANS.Advance(context.Background(), "agent-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.AgentStatus != "PENDING_DNS" {
		t.Errorf("agentStatus = %q", res.AgentStatus)
	}
	if len(res.DNSResults) != 1 || res.DNSResults[0].Published || res.DNSResults[0].Message != "add at your DNS host" {
		t.Errorf("dnsResults = %+v", res.DNSResults)
	}
	if _, err := c.ANS.Advance(context.Background(), "agent-1", false); err != nil {
		t.Fatal(err)
	}
}

func TestANSRevoke(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/revoke/agent-1" {
			t.Errorf("%s %s, want POST /ans/revoke/agent-1", r.Method, r.URL.Path)
		}
		m := ansBody(t, r)
		if m["confirm"] != "revoke" || m["reason"] != "KEY_COMPROMISE" || m["comments"] != "lost key" || m["dryRun"] != true {
			t.Errorf("body = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","agentStatus":"REVOKED","manualDnsCleanup":["_ans.myagent.example.com TXT"],"alreadyRevoked":true,"warnings":["clean up DNS"]}`)
	})

	res, err := c.ANS.Revoke(context.Background(), "agent-1", ANSRevokeInput{
		Reason:   "KEY_COMPROMISE",
		Comments: "lost key",
		DryRun:   true,
		Confirm:  "revoke",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.AgentStatus != "REVOKED" || !res.AlreadyRevoked {
		t.Errorf("res = %+v", res)
	}
	if len(res.ManualDNSCleanup) != 1 || res.ManualDNSCleanup[0] != "_ans.myagent.example.com TXT" {
		t.Errorf("cleanup = %v", res.ManualDNSCleanup)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "clean up DNS" {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestANSEnableDNSSEC(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/enableDnssec/agent-1" {
			t.Errorf("%s %s, want POST /ans/enableDnssec/agent-1", r.Method, r.URL.Path)
		}
		m := ansBody(t, r)
		if m["dryRun"] != true {
			t.Errorf("dryRun = %v, want true", m["dryRun"])
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","message":"DS record published"}`)
	})

	res, err := c.ANS.EnableDNSSEC(context.Background(), "agent-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "DS record published" {
		t.Errorf("res = %+v", res)
	}
}

func TestANSRotateIdentity(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ans/rotateIdentity/agent-1" {
			t.Errorf("%s %s, want POST /ans/rotateIdentity/agent-1", r.Method, r.URL.Path)
		}
		m := ansBody(t, r)
		if m["identityCsrPEM"] != "NEW-CSR" || m["dryRun"] != true {
			t.Errorf("body = %v", m)
		}
		io.WriteString(w, `{"status":"SUCCESS","agentId":"agent-1","ansName":"ans://v1.0.0.myagent.example.com","csrStatus":"SIGNED","identityCertificates":[{"fingerprint":"ff","validTo":"2027-01-01T00:00:00Z","keyType":"EC prime256v1"}],"note":"previous stays valid","warnings":["old cert still valid"]}`)
	})

	res, err := c.ANS.RotateIdentity(context.Background(), "agent-1", ANSRotateIdentityInput{
		IdentityCSRPEM: "NEW-CSR",
		DryRun:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.AgentID != "agent-1" || res.AnsName != "ans://v1.0.0.myagent.example.com" || res.CSRStatus != "SIGNED" || res.Note != "previous stays valid" {
		t.Errorf("res = %+v", res)
	}
	if len(res.IdentityCertificates) != 1 || res.IdentityCertificates[0].Fingerprint != "ff" || res.IdentityCertificates[0].KeyType != "EC prime256v1" {
		t.Errorf("certs = %+v", res.IdentityCertificates)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "old cert still valid" {
		t.Errorf("warnings = %v", res.Warnings)
	}
}
