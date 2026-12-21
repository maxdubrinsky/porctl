package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestDNSHistory(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/dns/history/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("query = %s, want empty", r.URL.RawQuery)
		}
		if r.Header.Get("X-API-Key") != "pk1_test" || r.Header.Get("X-Secret-API-Key") != "sk1_secret" {
			t.Errorf("credentials not injected: %v", r.Header)
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","restorePoints":[
			{"id":1240,"takenAt":"2026-09-16 22:14:19","reason":"before-restore-1234","source":"auto","recordCount":9,"matchesLive":true},
			{"id":"1234","takenAt":"2026-09-16 20:00:00","reason":"before-edit","source":"cli","recordCount":"7","matchesLive":"0"}
		]}`)
	})

	res, err := c.DNS.History(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || len(res.RestorePoints) != 2 {
		t.Fatalf("history = %+v", res)
	}
	if rp := res.RestorePoints[0]; rp.ID != 1240 || rp.TakenAt != "2026-09-16 22:14:19" || rp.Reason != "before-restore-1234" || rp.Source != "auto" || rp.RecordCount != 9 || !rp.MatchesLive.Bool() {
		t.Errorf("restorePoints[0] = %+v", rp)
	}
	if rp := res.RestorePoints[1]; rp.ID != 1234 || rp.RecordCount != 7 || rp.MatchesLive.Bool() {
		t.Errorf("restorePoints[1] = %+v", rp)
	}
}

func TestDNSDiff(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/dns/diff/example.com/1234" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","snapshot":{"id":1234,"takenAt":"2026-09-16 22:14:19","reason":"before-edit"},"missing":[{"name":"www.example.com","type":"A","content":"203.0.113.10","ttl":600,"prio":null}],"extra":[{"name":"example.com","type":"MX","content":"mail.example.com","ttl":"3600","prio":"10"}],"inSync":false}`)
	})

	res, err := c.DNS.Diff(context.Background(), "example.com", 1234)
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Snapshot.ID != 1234 || res.Snapshot.TakenAt != "2026-09-16 22:14:19" || res.Snapshot.Reason != "before-edit" {
		t.Errorf("diff envelope = %+v", res)
	}
	if res.InSync.Bool() {
		t.Errorf("inSync = true, want false")
	}
	if len(res.Missing) != 1 {
		t.Fatalf("missing len = %d, want 1", len(res.Missing))
	}
	if m := res.Missing[0]; m.Name != "www.example.com" || m.Type != "A" || m.Content != "203.0.113.10" || m.TTL != 600 || m.Prio != nil {
		t.Errorf("missing[0] = %+v", m)
	}
	if len(res.Extra) != 1 {
		t.Fatalf("extra len = %d, want 1", len(res.Extra))
	}
	if e := res.Extra[0]; e.Name != "example.com" || e.Type != "MX" || e.Content != "mail.example.com" || e.TTL != 3600 || e.Prio == nil || *e.Prio != 10 {
		t.Errorf("extra[0] = %+v", e)
	}
}

func TestDNSPreflight(t *testing.T) {
	t.Run("with intent", func(t *testing.T) {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("method = %s, want GET", r.Method)
			}
			if r.URL.Path != "/dns/preflight/example.com" {
				t.Errorf("path = %s", r.URL.Path)
			}
			if got := r.URL.Query().Get("intent"); got != "move-nameservers" {
				t.Errorf("intent = %q, want move-nameservers", got)
			}
			io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","intent":"move-nameservers","safe":false,"blockers":["dnssec-active"],"warnings":["nameservers-ours"],"checks":[{"id":"dnssec-active","severity":"blocker","ok":false,"title":"DNSSEC is active","detail":"DS records are published","next_action":"Remove DNSSEC first"},{"id":"apex-resolves","severity":"warning","ok":true,"title":"Apex resolves","detail":"A record present"}]}`)
		})

		res, err := c.DNS.Preflight(context.Background(), "example.com", "move-nameservers")
		if err != nil {
			t.Fatal(err)
		}
		if res.Domain != "example.com" || res.Intent != "move-nameservers" || res.Safe.Bool() {
			t.Errorf("preflight = %+v", res)
		}
		if len(res.Blockers) != 1 || res.Blockers[0] != "dnssec-active" || len(res.Warnings) != 1 || res.Warnings[0] != "nameservers-ours" {
			t.Errorf("blockers=%v warnings=%v", res.Blockers, res.Warnings)
		}
		if len(res.Checks) != 2 {
			t.Fatalf("checks len = %d, want 2", len(res.Checks))
		}
		if ch := res.Checks[0]; ch.ID != "dnssec-active" || ch.Severity != "blocker" || ch.OK.Bool() || ch.Title != "DNSSEC is active" || ch.Detail != "DS records are published" || ch.NextAction != "Remove DNSSEC first" {
			t.Errorf("checks[0] = %+v", ch)
		}
		if ch := res.Checks[1]; ch.ID != "apex-resolves" || !ch.OK.Bool() || ch.NextAction != "" {
			t.Errorf("checks[1] = %+v", ch)
		}
	})

	t.Run("default intent", func(t *testing.T) {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("method = %s, want GET", r.Method)
			}
			if r.URL.Path != "/dns/preflight/example.com" {
				t.Errorf("path = %s", r.URL.Path)
			}
			if r.URL.RawQuery != "" {
				t.Errorf("query = %s, want empty", r.URL.RawQuery)
			}
			io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","intent":"general","safe":true,"blockers":[],"warnings":[],"checks":[]}`)
		})

		res, err := c.DNS.Preflight(context.Background(), "example.com", "")
		if err != nil {
			t.Fatal(err)
		}
		if res.Intent != "general" || !res.Safe.Bool() || len(res.Blockers) != 0 || len(res.Warnings) != 0 {
			t.Errorf("preflight = %+v", res)
		}
	})
}

func TestDNSScan(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/dns/scan/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","recordCount":3,"records":[
			{"name":"","type":"A","content":"203.0.113.10","ttl":600,"prio":null},
			{"name":"www","type":"CNAME","content":"example.com","ttl":"600"},
			{"name":"example.com","type":"MX","content":"mail.example.com","ttl":3600,"prio":"10"}
		]}`)
	})

	res, err := c.DNS.Scan(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.RecordCount != 3 || len(res.Records) != 3 {
		t.Fatalf("scan = %+v", res)
	}
	if r := res.Records[0]; r.Name != "" || r.Type != "A" || r.Content != "203.0.113.10" || r.TTL != 600 || r.Prio != nil {
		t.Errorf("records[0] = %+v", r)
	}
	if r := res.Records[1]; r.Name != "www" || r.Type != "CNAME" || r.Content != "example.com" || r.TTL != 600 || r.Prio != nil {
		t.Errorf("records[1] = %+v", r)
	}
	if r := res.Records[2]; r.Name != "example.com" || r.Type != "MX" || r.TTL != 3600 || r.Prio == nil || *r.Prio != 10 {
		t.Errorf("records[2] = %+v", r)
	}
}

func TestDNSImport(t *testing.T) {
	var gotBody map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/dns/import/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		gotBody = nil
		json.Unmarshal(body, &gotBody)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","created":1,"skipped":1,"failed":1,"failures":[{"name":"bad","type":"A","content":"not-an-ip","reason":"invalid content"}],"warnings":["delegated elsewhere"]}`)
	})

	prio := FlexInt(10)
	res, err := c.DNS.Import(context.Background(), "example.com", ImportInput{
		Records: []DNSRecordInput{
			{Name: "www", Type: "A", Content: "203.0.113.10", TTL: 600},
			{Name: "example.com", Type: "MX", Content: "mail.example.com", Prio: &prio},
		},
		DryRun: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Created != 1 || res.Skipped != 1 || res.Failed != 1 {
		t.Errorf("import result = %+v", res)
	}
	if len(res.Failures) != 1 || res.Failures[0].Name != "bad" || res.Failures[0].Type != "A" || res.Failures[0].Content != "not-an-ip" || res.Failures[0].Reason != "invalid content" {
		t.Errorf("failures = %+v", res.Failures)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "delegated elsewhere" {
		t.Errorf("warnings = %v", res.Warnings)
	}
	if gotBody["apikey"] != "pk1_test" || gotBody["secretapikey"] != "sk1_secret" {
		t.Errorf("credentials not injected: %v", gotBody)
	}
	if gotBody["dryRun"] != true {
		t.Errorf("dryRun = %v, want true", gotBody["dryRun"])
	}
	recs, ok := gotBody["records"].([]any)
	if !ok || len(recs) != 2 {
		t.Fatalf("records = %v, want 2", gotBody["records"])
	}
	r0, _ := recs[0].(map[string]any)
	if r0["name"] != "www" || r0["type"] != "A" || r0["content"] != "203.0.113.10" || r0["ttl"] != float64(600) {
		t.Errorf("records[0] = %v", r0)
	}
	if _, has := r0["notes"]; has {
		t.Errorf("records[0] unexpectedly has notes: %v", r0)
	}
	r1, _ := recs[1].(map[string]any)
	if r1["name"] != "example.com" || r1["type"] != "MX" || r1["content"] != "mail.example.com" || r1["prio"] != float64(10) {
		t.Errorf("records[1] = %v", r1)
	}

	if _, err := c.DNS.Import(context.Background(), "example.com", ImportInput{}); err != nil {
		t.Fatal(err)
	}
	if _, has := gotBody["records"]; has {
		t.Errorf("scan-driven import sent records: %v", gotBody)
	}
	if _, has := gotBody["dryRun"]; has {
		t.Errorf("scan-driven import sent dryRun: %v", gotBody)
	}
	if gotBody["apikey"] != "pk1_test" || gotBody["secretapikey"] != "sk1_secret" {
		t.Errorf("credentials not injected: %v", gotBody)
	}
}

func TestDNSRestore(t *testing.T) {
	var gotBody map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/dns/restore/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		gotBody = nil
		json.Unmarshal(body, &gotBody)
		if gotBody["dryRun"] == true {
			io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","restoredFrom":1234,"previousStateSavedAs":1240,"restored":2,"removed":1,"failed":[{"name":"example.com","type":"ALIAS","reason":"managed elsewhere"}],"warnings":["delegated elsewhere"],"dryRun":true}`)
			return
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","restoredFrom":1234,"previousStateSavedAs":null,"restored":0,"removed":0}`)
	})

	res, err := c.DNS.Restore(context.Background(), "example.com", RestoreInput{SnapshotID: 1234, Prune: true, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody["apikey"] != "pk1_test" || gotBody["secretapikey"] != "sk1_secret" {
		t.Errorf("credentials not injected: %v", gotBody)
	}
	if gotBody["snapshotId"] != float64(1234) || gotBody["prune"] != true || gotBody["dryRun"] != true {
		t.Errorf("restore body = %v", gotBody)
	}
	if res.Domain != "example.com" || res.RestoredFrom != 1234 || res.Restored != 2 || res.Removed != 1 {
		t.Errorf("restore result = %+v", res)
	}
	if res.PreviousStateSavedAs == nil || res.PreviousStateSavedAs.Int() != 1240 {
		t.Errorf("previousStateSavedAs = %v, want 1240", res.PreviousStateSavedAs)
	}
	if len(res.Failed) != 1 || res.Failed[0].Name != "example.com" || res.Failed[0].Type != "ALIAS" || res.Failed[0].Reason != "managed elsewhere" {
		t.Errorf("failed = %+v", res.Failed)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "delegated elsewhere" {
		t.Errorf("warnings = %v", res.Warnings)
	}

	res, err = c.DNS.Restore(context.Background(), "example.com", RestoreInput{SnapshotID: 1234})
	if err != nil {
		t.Fatal(err)
	}
	if _, has := gotBody["prune"]; has {
		t.Errorf("prune sent when false: %v", gotBody)
	}
	if _, has := gotBody["dryRun"]; has {
		t.Errorf("dryRun sent when false: %v", gotBody)
	}
	if res.PreviousStateSavedAs != nil {
		t.Errorf("previousStateSavedAs = %v, want nil", res.PreviousStateSavedAs)
	}
	if res.Restored != 0 || res.Removed != 0 || len(res.Failed) != 0 {
		t.Errorf("restore result = %+v", res)
	}
}
